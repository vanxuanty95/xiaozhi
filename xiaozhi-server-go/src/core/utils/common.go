package utils

import (
	"os"
	"time"
)

// GetProjectDir gets project root directory
func GetProjectDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	return dir
}

// MinDuration helper function: returns the smaller of two time intervals
func MinDuration(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}
