package main

import (
	"fmt"
	"os"

	"github.com/Rfaria06/coop-menu-scraper/tui"
)

func main() {
	if err := tui.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
