package record

import (
	"os"
	"path/filepath"
	"time"

	"github.com/sirupsen/logrus"
)

// minFreeBytes is the minimum free space threshold (default 1GB).
var minFreeBytes uint64 = 1024 * 1024 * 1024

// SetMinFreeBytes configures the disk water level threshold.
func SetMinFreeBytes(bytes uint64) {
	minFreeBytes = bytes
}

// HasSpace checks if any storage path has enough free space.
func HasSpace() bool {
	for _, storagePath := range config.Record.StoragePath {
		stat, err := DiskUsage(storagePath)
		if err != nil {
			continue
		}
		if stat.Free > minFreeBytes {
			return true
		}
	}
	return false
}

// StartCleanup starts a periodic cleanup goroutine that removes expired recordings.
// maxAge is the maximum age of recordings to keep.
func StartCleanup(maxAge time.Duration) {
	if maxAge <= 0 {
		maxAge = 7 * 24 * time.Hour // default 7 days
	}
	go func() {
		for range time.Tick(time.Hour) {
			cutoff := time.Now().Add(-maxAge).Unix()
			for _, storagePath := range config.Record.StoragePath {
				cleanExpired(storagePath, cutoff)
			}
		}
	}()
}

func cleanExpired(rootPath string, cutoffUnix int64) {
	cutoff := time.Unix(cutoffUnix, 0)
	_ = filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if info.ModTime().Before(cutoff) {
			log.WithFields(logrus.Fields{
				"path":    path,
				"modTime": info.ModTime(),
			}).Info("Cleanup expired block")
			os.Remove(path)
		}
		return nil
	})
	// Clean empty directories
	_ = filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil || !info.IsDir() || path == rootPath {
			return nil
		}
		entries, _ := os.ReadDir(path)
		if len(entries) == 0 {
			os.Remove(path)
		}
		return nil
	})
}
