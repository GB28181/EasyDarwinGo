package utils

import (
	"os"
)

// EnsureLogDir creates the log directory if it doesn't exist.
func EnsureLogDir(dir string) error {
	if dir == "" {
		dir = "./log"
	}
	return os.MkdirAll(dir, 0755)
}
