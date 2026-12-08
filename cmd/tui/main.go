package main

import (
	"log"

	"github.com/anhang204/Netcentric_Project/internal/tui/shell"
)

func main() {
	if err := shell.Run(); err != nil {
		log.Fatal(err)
	}
}
