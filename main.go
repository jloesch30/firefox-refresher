package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	interval := flag.Int("interval", 5, "Refresh interval in seconds")
	flag.Parse()

	if *interval < 1 {
		fmt.Println("Error: interval must be at least 1 second")
		os.Exit(1)
	}

	fmt.Printf("Firefox Auto-Refresher starting...\n")
	fmt.Printf("Refreshing active tab every %d seconds\n", *interval)
	fmt.Printf("Press Ctrl+C to stop\n\n")

	// Setup signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	ticker := time.NewTicker(time.Duration(*interval) * time.Second)
	defer ticker.Stop()

	// Perform first refresh immediately
	refreshFirefoxTab()

	for {
		select {
		case <-ticker.C:
			refreshFirefoxTab()
		case <-sigChan:
			fmt.Println("\nStopping auto-refresher...")
			return
		}
	}
}

func refreshFirefoxTab() {
	script := `
		tell application "Firefox Developer Edition"
			activate
			tell application "System Events"
				keystroke "r" using command down
			end tell
		end tell
	`

	cmd := exec.Command("osascript", "-e", script)
	err := cmd.Run()

	if err != nil {
		fmt.Printf("[%s] Error refreshing: %v\n", time.Now().Format("15:04:05"), err)
	} else {
		fmt.Printf("[%s] Refreshed\n", time.Now().Format("15:04:05"))
	}
}
