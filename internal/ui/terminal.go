package ui

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

// SignalHandler sets up signal handling for graceful shutdown
func SignalHandler(cleanup func()) {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Fprintln(os.Stderr, "\nInterrupted by user")
		cleanup()
		os.Exit(130) // Exit code for Ctrl+C
	}()
}

// PrintError prints an error message to stderr
func PrintError(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "Error: "+format+"\n", args...)
}

// PrintInfo prints an informational message to stderr
func PrintInfo(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}

// PrintSuccess prints a success message to stderr
func PrintSuccess(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}
