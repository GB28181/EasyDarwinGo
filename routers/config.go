package routers

import "github.com/go-ini/ini"

type ConfigHTTP struct {
	Static          string   `ini:"static"`
	TokenTimeout    int      `ini:"token_timeout"`
	DefaultUsername string   `ini:"default_username"`
	DefaultPassword string   `ini:"default_password"`
	SessionSecret   string   `ini:"session_secret"`
	CORSOrigins     []string `ini:"cors_origins"`
}

type ConfigLog struct {
	Level string `ini:"level"`
}

type Config struct {
	HTTP ConfigHTTP `ini:"http"`
	Log  ConfigLog  `ini:"log"`
}

var config *Config

func initConfig() error {
	config = &Config{
		HTTP: ConfigHTTP{
			Static:          "./www",
			TokenTimeout:    7 * 86400,
			DefaultUsername: "admin",
			DefaultPassword: "admin",
			SessionSecret:   "easydarwin-session-secret",
			CORSOrigins:     []string{},
		},
		Log: ConfigLog{
			Level: "info",
		},
	}
	_ = ini.MapTo(config, "./easydarwin.ini")
	return nil
}

// ReloadConfig re-reads the configuration file.
func ReloadConfig() {
	_ = ini.MapTo(config, "./easydarwin.ini")
}
