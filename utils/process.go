package utils

import (
	"log"
	"os"
)

func PauseExit() {
	log.Println("Press Enter to exit")
	os.Stdin.Read(make([]byte, 1))
	os.Exit(0)
}
