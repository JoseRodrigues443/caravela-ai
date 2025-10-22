package main

import (
	"fmt"
	"os"

	cmd "caravela-ai/src/cmd"
)

// Version is set during build using ldflags
var Version = "dev"

func main() {
	fmt.Println("Starting Caravela AI", Version)

	// Execute the CLI
	if err := cmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
