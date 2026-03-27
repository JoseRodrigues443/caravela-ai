package cmd

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"

	"caravela-ai/src/api"
	"caravela-ai/src/core/database"

	// Import Swagger docs
	_ "caravela-ai/docs/swagger"

	"github.com/spf13/cobra"
)

var (
	serverPort   int
	serverHost   string
	databasePath string
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the REST API server",
	Long: `Start the REST API server to expose data to the Tauri frontend.
The server provides endpoints for querying issues, pull requests, work items,
notifications, messages, and channels from the integrated services.`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := runServer(); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	},
}

func init() {
	serveCmd.Flags().IntVarP(&serverPort, "port", "p", 8765, "Port to listen on")
	serveCmd.Flags().StringVarP(&serverHost, "host", "H", "localhost", "Host to bind to")
	serveCmd.Flags().StringVarP(&databasePath, "database", "d", "caravela.db", "Path to SQLite database")
}

func runServer() error {
	// Set up file logging
	logFile, err := os.OpenFile("caravela-ai.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err == nil {
		// Do not defer close because we want it to stay open for the lifetime of the process
		multiWriter := io.MultiWriter(os.Stdout, logFile)
		log.SetOutput(multiWriter)
	} else {
		log.Printf("Warning: Failed to open log file caravela-ai.log: %v\n", err)
	}

	// Initialize database
	db, err := database.OpenDB(databasePath)
	if err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}
	defer db.Close()

	// Create repository
	repo := database.NewRepository(db)

	// Create data store
	store, err := database.NewDataStoreFromDB(db)
	if err != nil {
		return fmt.Errorf("failed to create data store: %w", err)
	}

	// Create server
	addr := fmt.Sprintf("%s:%d", serverHost, serverPort)
	server := api.NewServer(repo, store, addr)

	// Setup graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Start server with graceful shutdown
	if err := server.StartWithGracefulShutdown(ctx); err != nil {
		return fmt.Errorf("server stopped: %w", err)
	}

	log.Println("Server shutdown complete")
	return nil
}
