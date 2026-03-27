package main

import (
	"fmt"
	"os"

	cmd "caravela-ai/src/cmd"

	"github.com/joho/godotenv"
)

// Version is set during build using ldflags
var Version = "dev"

func main() {
	// Load .env from the current working directory (ignored if missing)
	_ = godotenv.Load()

	fmt.Println("Starting Caravela AI", Version)

	// Execute the CLI
	if err := cmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
