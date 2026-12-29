package rtsp

import (
	"github.com/GB28181/EasyDarwin/models"
)

// RedisUserProvider implements UserProvider using Redis-backed user storage.
// This is the production implementation that persists users across restarts.
type RedisUserProvider struct{}

// NewRedisUserProvider creates a Redis-backed user provider.
func NewRedisUserProvider() *RedisUserProvider {
	return &RedisUserProvider{}
}

// GetPassword returns the password for the given username from Redis.
// Falls back to the default admin user if no user record exists in Redis.
func (p *RedisUserProvider) GetPassword(username string) (string, error) {
	pwd, err := models.GetUserPassword(username)
	if err != nil {
		// Fallback to default admin from config
		if username == models.GetDefaultUsername() {
			return models.GetDefaultPassword(), nil
		}
		return "", err
	}
	return pwd, nil
}
