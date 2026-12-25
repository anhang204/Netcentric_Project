// [DEMO FLOW 0 - STARTUP: STEP 3/3 - TUI CLIENT PROCESS]
// Terminal client entrypoint. Launch one instance per user/device (e.g. An & Vy).
// Delegates UI setup, login lifecycle, and background network workers to internal/tui/shell.
package main

import (
	"log"

	"github.com/anhang204/Netcentric_Project/internal/tui/shell"
)

func main() {
	// Starts the tview event loop beginning at the Login/Register screen.
	if err := shell.Run(); err != nil {
		log.Fatal(err)
	}
}
