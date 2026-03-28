package cmd

import (
	"caravela-ai/src/core/database"
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	serviceName   string
	serviceType   string
	serviceConfig string
	configFile    string
	active        bool
)

// registerCmd represents the register command
var registerCmd = &cobra.Command{
	Use:   "register",
	Short: "Register a new service integration",
	Long: `Register a new service integration with the system.
This command allows you to add integrations like GitHub, Slack, Jira, Gmail, etc.`,
	Example: `  # Register a GitHub service
  caravela-ai register --name "My GitHub" --type github --config '{"token":"ghp_xxx","username":"myuser"}' --active

  # Register a Slack service from a config file
  caravela-ai register --name "Team Slack" --type slack --config-file slack-config.json

  # Register a Gmail service
  caravela-ai register --name "My Gmail" --type gmail --config '{"client_id":"xxx.apps.googleusercontent.com","client_secret":"GOCSPX-xxx","refresh_token":"1//xxx","email":"user@gmail.com"}' --active`,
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

		// Parse the configuration
		var config map[string]interface{}
		if configFile != "" {
			// Read configuration from file
			data, err := os.ReadFile(configFile)
			if err != nil {
				return fmt.Errorf("failed to read config file: %w", err)
			}
			if err := json.Unmarshal(data, &config); err != nil {
				return fmt.Errorf("failed to parse config file: %w", err)
			}
		} else if serviceConfig != "" {
			// Parse configuration from string
			if err := json.Unmarshal([]byte(serviceConfig), &config); err != nil {
				return fmt.Errorf("failed to parse config: %w", err)
			}
		} else {
			return fmt.Errorf("either --config or --config-file must be provided")
		}

		// Create the service
		service := &database.Service{
			Name:     serviceName,
			Type:     serviceType,
			Endpoint: "", // Will be set based on type
			Active:   active,
		}

		// Convert config to JSON for storage
		configJSON, err := json.Marshal(map[string]interface{}{
			"settings": config,
		})
		if err != nil {
			return fmt.Errorf("failed to marshal config: %w", err)
		}
		service.Config = configJSON

		// Set endpoint based on type
		switch serviceType {
		case "github":
			service.Endpoint = "https://api.github.com"
		case "slack":
			service.Endpoint = "https://slack.com/api"
		case "jira":
			// For Jira, use baseURL if available, otherwise use endpoint
			if baseURL, ok := config["baseURL"].(string); ok {
				service.Endpoint = baseURL
			} else if endpoint, ok := config["endpoint"].(string); ok {
				service.Endpoint = endpoint
			} else {
				return fmt.Errorf("jira requires either 'baseURL' or 'endpoint' in config")
			}
		case "gmail":
			service.Endpoint = "https://gmail.googleapis.com"
		case "gitlab":
			service.Endpoint = "https://gitlab.com/api/v4"
		case "zapier":
			if endpoint, ok := config["endpoint"].(string); ok {
				service.Endpoint = endpoint
			} else {
				service.Endpoint = "https://hooks.zapier.com"
			}
		case "n8n":
			if baseURL, ok := config["base_url"].(string); ok && baseURL != "" {
				service.Endpoint = baseURL
			} else if endpoint, ok := config["endpoint"].(string); ok && endpoint != "" {
				service.Endpoint = endpoint
			} else {
				return fmt.Errorf("n8n requires 'base_url' (or 'endpoint') in config")
			}
		case "spotify_desktop":
			service.Endpoint = "local://spotify-desktop"
		case "cursor":
			service.Endpoint = "local://cursor"
		default:
			return fmt.Errorf("unsupported service type: %s", serviceType)
		}

		// Create the service in the database
		if err := db.CreateService(service); err != nil {
			return fmt.Errorf("failed to create service: %w", err)
		}

		fmt.Printf("✓ Service '%s' (type: %s) registered successfully with ID: %d\n", serviceName, serviceType, service.ID)
		if active {
			fmt.Println("  Status: Active")
		} else {
			fmt.Println("  Status: Inactive")
		}

		return nil
	},
}

func init() {
	registerCmd.Flags().StringVar(&serviceName, "name", "", "Name of the service (required)")
	registerCmd.Flags().StringVar(&serviceType, "type", "", "Type of the service: github, gitlab, slack, jira, gmail, zapier, n8n, etc. (required)")
	registerCmd.Flags().StringVar(&serviceConfig, "config", "", "Service configuration as JSON string")
	registerCmd.Flags().StringVar(&configFile, "config-file", "", "Path to service configuration JSON file")
	registerCmd.Flags().BoolVar(&active, "active", true, "Whether the service is active")

	// Mark required flags - errors are ignored here as they only occur with invalid flag names
	_ = registerCmd.MarkFlagRequired("name")
	_ = registerCmd.MarkFlagRequired("type")
}
