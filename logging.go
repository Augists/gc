package main

import (
	"os"

	"github.com/charmbracelet/log"
)

func setupLogger(verboseCount int) {
	log.SetOutput(os.Stderr)
	switch verboseCount {
	case 0:
		log.SetLevel(log.ErrorLevel)
	case 1:
		log.SetLevel(log.InfoLevel)
	default:
		log.SetLevel(log.DebugLevel)
	}
}
