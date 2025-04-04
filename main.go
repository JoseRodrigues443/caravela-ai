package main

import (
	"fmt"
	"log"
)

// Version is set during build using ldflags
var Version = "dev"

func main() {
	fmt.Println("Starting Caravela AI", Version)

	// Import and initialize your modules here
	// Example:
	// db, err := database.Initialize()
	// if err != nil {
	//     log.Fatalf("Failed to initialize database: %v", err)
	// }

	log.Println("Caravela AI initialized successfully")
}
