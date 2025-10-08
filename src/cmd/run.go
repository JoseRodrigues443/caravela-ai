package main

import (
	"caravela-ai/src/core/database"
	"caravela-ai/src/core/service"
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
)

var (
	dryRun  bool
	timeout int
)

// runCmd represents the run command
var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Run data collection pipelines",
	Long: `Execute the data collection pipelines for all active services.
This command will fetch data from all registered and active integrations.`,
	Example: `  # Run pipelines with real API calls
  caravela-ai run

  # Run pipelines in dry-run mode (with fake data)
  caravela-ai run --dry-run

  # Run with a custom timeout
  caravela-ai run --timeout 300`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Initialize the database
		dbPath := os.Getenv("CARAVELA_DB_PATH")
		if dbPath == "" {
			dbPath = "./caravela.db"
		}

		masterPassword := os.Getenv("CARAVELA_MASTER_PASSWORD")
		if masterPassword == "" {
			masterPassword = "default-master-password" // TODO: Should be required in production
		}

		db, err := database.NewSQLiteStore(dbPath, masterPassword)
		if err != nil {
			return fmt.Errorf("failed to initialize database: %w", err)
		}
		defer db.Close()

		// Create service manager
		manager := service.NewManager(db)

		// Set up context with timeout
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
		defer cancel()

		fmt.Println("🚀 Starting pipeline execution...")
		if dryRun {
			fmt.Println("   Mode: DRY RUN (using fake data)")
		} else {
			fmt.Println("   Mode: LIVE (calling real APIs)")
		}

		// Execute pipelines with dry-run flag
		if err := manager.ExecutePipelines(ctx, dryRun); err != nil {
			return fmt.Errorf("pipeline execution failed: %w", err)
		}

		fmt.Println("\n✓ Pipeline execution completed successfully!")
		return nil
	},
}

func init() {
	runCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Run in dry-run mode with fake data (no real API calls)")
	runCmd.Flags().IntVar(&timeout, "timeout", 300, "Timeout in seconds for pipeline execution")
}
