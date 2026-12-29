package routers

import (
	"crypto/md5"
	"fmt"
	"net/http"

	"github.com/GB28181/EasyDarwin/models"
	"github.com/GB28181/EasyDarwin/sessions"
	"github.com/GB28181/EasyDarwin/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Login handles user authentication.
func (h *APIHandler) Login(c *gin.Context) {
	username := c.Query("username")
	password := c.Query("password") // frontend sends MD5(password)

	if username == "" || password == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "username and password required"})
		return
	}

	user, err := models.GetUserByName(username)
	if err != nil || user == nil {
		// Fallback to default admin from config
		if username == config.HTTP.DefaultUsername {
			expectedPwd := fmt.Sprintf("%x", md5.Sum([]byte(config.HTTP.DefaultPassword)))
			if password == expectedPwd {
				sess := sessions.Default(c)
				sess.Set("uid", "admin")
				sess.Set("name", username)
				sess.Set("roles", []string{"admin"})
				sess.Save()
				c.IndentedJSON(http.StatusOK, gin.H{"id": "admin", "name": username})
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	if !utils.CheckPassword(user.Password, password) {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}

	sess := sessions.Default(c)
	sess.Set("uid", user.ID)
	sess.Set("name", user.Name)
	sess.Set("roles", user.Roles)
	sess.Save()
	c.IndentedJSON(http.StatusOK, gin.H{"id": user.ID, "name": user.Name})
}

// Logout clears the session.
func (h *APIHandler) Logout(c *gin.Context) {
	sess := sessions.Default(c)
	sess.Destroy()
	sess.Save()
	c.IndentedJSON(http.StatusOK, "OK")
}

// GetUserInfo returns the current logged-in user.
func (h *APIHandler) GetUserInfo(c *gin.Context) {
	sess := sessions.Default(c)
	uid := sess.Get("uid")
	if uid == nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return
	}
	c.IndentedJSON(http.StatusOK, gin.H{
		"id":   uid,
		"name": sess.Get("name"),
	})
}

// DefaultLoginInfo returns default credentials for first-time setup.
func (h *APIHandler) DefaultLoginInfo(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, gin.H{
		"username": config.HTTP.DefaultUsername,
		"password": config.HTTP.DefaultPassword,
	})
}

// UserList returns a paginated list of users.
func (h *APIHandler) UserList(c *gin.Context) {
	users, err := models.ListUsers()
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Ensure default admin is in the list
	hasAdmin := false
	for _, u := range users {
		if u.Name == config.HTTP.DefaultUsername {
			hasAdmin = true
			break
		}
	}
	if !hasAdmin {
		users = append(users, &models.User{
			ID:   "admin",
			Name: config.HTTP.DefaultUsername,
		})
	}

	c.IndentedJSON(http.StatusOK, NewPageResponse(users))
}

// UserSave creates or updates a user.
func (h *APIHandler) UserSave(c *gin.Context) {
	id := c.Query("id")
	name := c.Query("name")

	if name == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "name required"})
		return
	}

	if id == "" {
		// New user
		id = uuid.New().String()
		defaultPwd, _ := utils.HashPassword(fmt.Sprintf("%x", md5.Sum([]byte(config.HTTP.DefaultPassword))))
		user := &models.User{
			ID:       id,
			Name:     name,
			Password: defaultPwd,
		}
		if err := models.SaveUser(user); err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	} else {
		// Update existing
		user, err := models.GetUser(id)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		user.Name = name
		if err := models.SaveUser(user); err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	c.IndentedJSON(http.StatusOK, "OK")
}

// UserRemove deletes a user.
func (h *APIHandler) UserRemove(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "id required"})
		return
	}
	if id == "admin" {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "cannot delete admin"})
		return
	}
	if err := models.RemoveUser(id); err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.IndentedJSON(http.StatusOK, "OK")
}

// UserResetPwd resets a user's password to the default.
func (h *APIHandler) UserResetPwd(c *gin.Context) {
	id := c.Query("id")
	if id == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "id required"})
		return
	}
	user, err := models.GetUser(id)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	user.Password, _ = utils.HashPassword(fmt.Sprintf("%x", md5.Sum([]byte(config.HTTP.DefaultPassword))))
	if err := models.SaveUser(user); err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.IndentedJSON(http.StatusOK, "OK")
}

// UserDefaultPwd returns the default password (for display).
func (h *APIHandler) UserDefaultPwd(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, config.HTTP.DefaultPassword)
}

// UserModifyPassword changes the current user's password.
func (h *APIHandler) UserModifyPassword(c *gin.Context) {
	oldPassword := c.Query("oldPassword")
	newPassword := c.Query("newPassword")

	if oldPassword == "" || newPassword == "" {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "oldPassword and newPassword required"})
		return
	}

	sess := sessions.Default(c)
	uid := sess.Get("uid")
	if uid == nil {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "not logged in"})
		return
	}

	uidStr := fmt.Sprintf("%v", uid)
	if uidStr == "admin" {
		// Admin uses config-based password
		expectedOld := fmt.Sprintf("%x", md5.Sum([]byte(config.HTTP.DefaultPassword)))
		if oldPassword != expectedOld {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "wrong old password"})
			return
		}
		// For admin, we'd need to update config. For now, create a user record.
		hashedPwd, _ := utils.HashPassword(newPassword)
		user := &models.User{
			ID:       "admin",
			Name:     config.HTTP.DefaultUsername,
			Password: hashedPwd,
		}
		models.SaveUser(user)
	} else {
		user, err := models.GetUser(uidStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		if !utils.CheckPassword(user.Password, oldPassword) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "wrong old password"})
			return
		}
		user.Password, _ = utils.HashPassword(newPassword)
		models.SaveUser(user)
	}

	c.IndentedJSON(http.StatusOK, "OK")
}
