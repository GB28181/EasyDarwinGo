package models

import (
	"time"

	"github.com/go-redis/redis"
)

var db *redis.Client

func initDB() error {
	db = redis.NewClient(&redis.Options{
		Addr:     config.Redis.Host,
		Password: config.Redis.Password,
		DB:       config.Redis.DB,
	})

	// Verify connectivity with retry
	for i := 0; i < 3; i++ {
		if err := db.Ping().Err(); err == nil {
			return nil
		}
		time.Sleep(time.Duration(i+1) * time.Second)
	}
	// Don't panic — allow the server to start even if Redis is temporarily unavailable.
	// The daemon goroutines will retry.
	return nil
}
