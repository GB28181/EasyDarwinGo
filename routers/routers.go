package routers

import (
	"fmt"
	"mime"
	"net/http"

	"github.com/gin-contrib/pprof"
	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
	"github.com/GB28181/EasyDarwin/cors"
	"github.com/GB28181/EasyDarwin/sessions"
	gsessions "github.com/gorilla/sessions"
	validator "github.com/go-playground/validator/v10"
)

/**
 * @apiDefine simpleSuccess
 * @apiSuccessExample 成功
 * HTTP/1.1 200 OK
 */

/**
 * @apiDefine authError
 * @apiErrorExample 认证失败
 * HTTP/1.1 401 access denied
 */

/**
 * @apiDefine pageParam
 * @apiParam {Number} start 分页开始,从零开始
 * @apiParam {Number} limit 分页大小
 * @apiParam {String} [sort] 排序字段
 * @apiParam {String=ascending,descending} [order] 排序顺序
 * @apiParam {String} [q] 查询参数
 */

/**
 * @apiDefine pageSuccess
 * @apiSuccess (200) {Number} total 总数
 * @apiSuccess (200) {Array} rows 分页数据
 */

/**
 * @apiDefine timeInfo
 * @apiSuccess (200) {String} rows.createAt 创建时间, YYYY-MM-DD HH:mm:ss
 * @apiSuccess (200) {String} rows.updateAt 结束时间, YYYY-MM-DD HH:mm:ss
 */

var Router *gin.Engine

func init() {
	mime.AddExtensionType(".svg", "image/svg+xml")
	mime.AddExtensionType(".m3u8", "application/vnd.apple.mpegurl")
	mime.AddExtensionType(".ts", "video/mp2t")
	mime.AddExtensionType(".css", "text/css; charset=utf-8")

	gin.DisableConsoleColor()
	gin.SetMode(gin.ReleaseMode)
}

func Errors() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		for _, err := range c.Errors {
			switch err.Type {
			case gin.ErrorTypeBind:
				switch err.Err.(type) {
				case validator.ValidationErrors:
					errs := err.Err.(validator.ValidationErrors)
					for _, err := range errs {
						c.AbortWithStatusJSON(http.StatusBadRequest,
							fmt.Sprintf("%s %s", err.Field(), err.Tag()))
						return
					}
				default:
					log.Println(err.Err.Error())
					c.AbortWithStatusJSON(http.StatusBadRequest, "Inner Error")
					return
				}
			}
		}
	}
}

func NeedLogin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if sessions.Default(c).Get("uid") == nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, "Unauthorized")
			return
		}
		c.Next()
	}
}

// RequireRole checks if the current user has the required role.
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		sess := sessions.Default(c)
		roles := sess.Get("roles")
		if roles == nil {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		roleList, ok := roles.([]string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		for _, r := range roleList {
			if r == role || r == "admin" {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
	}
}

// Init API of RTSP server
func Init() (err error) {
	Router = gin.New()
	pprof.Register(Router)
	Router.Use(gin.Recovery())
	Router.Use(Errors())
	Router.Use(corsConfig())
	Router.Use(TraceID())

	// Session middleware (cookie-based, secret from config)
	sessionStore := gsessions.NewCookieStore([]byte(config.HTTP.SessionSecret))
	sessionStore.Options = &gsessions.Options{
		Path:     "/",
		MaxAge:   config.HTTP.TokenTimeout,
		HttpOnly: true,
	}
	Router.Use(sessions.Sessions("easydarwin", &cookieStoreAdapter{store: sessionStore}))

	Router.Use(static.Serve("/", static.LocalFile(config.HTTP.Static, true)))

	// Public routes (no auth required; login is rate-limited)
	{
		api := Router.Group("/api/v1")
		api.GET("/defaultlogininfo", API.DefaultLoginInfo)
		api.GET("/login", RateLimit(loginLimiter), API.Login)
		api.GET("/logout", API.Logout)
	}

	// Protected API routes
	{
		api := Router.Group("/api/v1", NeedLogin())
		api.GET("/userinfo", API.GetUserInfo)
		api.GET("/serverinfo", API.GetServerInfo)
		api.GET("/restart", API.Restart)

		api.GET("/pushers", API.Pushers)
		api.GET("/players", API.Players)

		api.GET("/stream/start", API.StreamStart)
		api.GET("/stream/stop", API.StreamStop)

		api.GET("/record/start", API.StartRecord)
		api.GET("/record/stop", API.StopRecord)
		api.GET("/record/search", API.SearchRecord)
		api.GET("/record", API.QueryRecord)
	}

	// User management routes (protected, admin only)
	{
		user := Router.Group("/user", NeedLogin(), RequireRole("admin"))
		user.GET("/list", API.UserList)
		user.GET("/save", API.UserSave)
		user.GET("/remove", API.UserRemove)
		user.GET("/resetPwd", API.UserResetPwd)
		user.GET("/defaultPwd", API.UserDefaultPwd)
		user.GET("/modify-password", API.UserModifyPassword)
	}

	// HLS / FLV streaming (protected)
	{
		hls := Router.Group("/hls", NeedLogin())
		hls.GET("/:path/playlist.m3u8", API.HLSPlaylist)
	}
	{
		flv := Router.Group("/flv", NeedLogin())
		flv.GET("/:path", API.FLVStream)
	}

	// WebSocket for real-time stream status (protected)
	{
		ws := Router.Group("/ws", NeedLogin())
		ws.GET("/streams", API.StreamWS)
	}

	// Health check (public, no auth)
	Router.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Prometheus metrics (public, no auth for scraping)
	Router.GET("/metrics", API.Metrics)

	return
}

func corsConfig() gin.HandlerFunc {
	if len(config.HTTP.CORSOrigins) == 0 {
		return cors.Default()
	}
	cfg := cors.DefaultConfig()
	cfg.AllowOriginFunc = nil
	cfg.AllowAllOrigins = false
	cfg.AllowOrigins = config.HTTP.CORSOrigins
	return cors.New(cfg)
}

// cookieStoreAdapter adapts gorilla CookieStore to our sessions.Store interface.
type cookieStoreAdapter struct {
	store *gsessions.CookieStore
}

func (a *cookieStoreAdapter) Get(r *http.Request, name string) (*gsessions.Session, error) {
	return a.store.Get(r, name)
}

func (a *cookieStoreAdapter) New(r *http.Request, name string) (*gsessions.Session, error) {
	return a.store.New(r, name)
}

func (a *cookieStoreAdapter) Save(r *http.Request, w http.ResponseWriter, s *gsessions.Session) error {
	return a.store.Save(r, w, s)
}

func (a *cookieStoreAdapter) RenewID(r *http.Request, w http.ResponseWriter, s *gsessions.Session) error {
	return nil
}

func (a *cookieStoreAdapter) Options(opts sessions.Options) {
	a.store.Options = &gsessions.Options{
		Path:     opts.Path,
		Domain:   opts.Domain,
		MaxAge:   opts.MaxAge,
		Secure:   opts.Secure,
		HttpOnly: opts.HttpOnly,
	}
}
