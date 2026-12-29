package models

import (
	"os"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

// TestMain sets up an in-process Redis mock for all tests in this package.
func TestMain(m *testing.M) {
	mr, err := miniredis.Run()
	if err != nil {
		panic("failed to start miniredis: " + err.Error())
	}
	defer mr.Close()

	// Replace the package-level db with a client pointing to miniredis.
	db = redis.NewClient(&redis.Options{
		Addr: mr.Addr(),
		DB:   0,
	})

	os.Exit(m.Run())
}
