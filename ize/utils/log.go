// Package utils holds small helpers shared by the commands.
package utils

import "fmt"

// LogDone prints a completed-step message.
func LogDone(msg string) {
	fmt.Printf("✅  %s\n", msg)
}

// LogStart prints a started-step message.
func LogStart(msg string) {
	fmt.Printf("▶️  %s\n", msg)
}
