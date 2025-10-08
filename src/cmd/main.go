package main

import (
	"fmt"
	"os"

	"caravela-ai/src/pkg/utils"

	"github.com/spf13/cobra"
)

var (
	cfgFile string
	verbose bool
)

func main() {
	// Execute the root command
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "caravela-ai",
	Short: "A CLI tool for managing integrations and data collection",
	Long: `Caravela AI - A Command Line Interface for managing service integrations and data collection.
It provides functionalities for users to register services, manage credentials,
and run data collection pipelines from various sources like GitHub, Slack, Jira, etc.`,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		// Setup logging based on verbose flag
		if verbose {
			utils.SetLogLevel("debug")
		} else {
			utils.SetLogLevel("info")
		}

		// Initialize config
		if err := utils.InitConfig(cfgFile); err != nil {
			fmt.Printf("Error initializing config: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	// Define flags for the root command
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.myproject.yaml)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "enable verbose output")

	// Add commands
	rootCmd.AddCommand(userCmd)
	rootCmd.AddCommand(credentialCmd)
	rootCmd.AddCommand(serviceCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(registerCmd)
	rootCmd.AddCommand(runCmd)
}

// versionCmd represents the version command
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Caravela AI v0.1.0")
	},
}

// userCmd represents the user command
var userCmd = &cobra.Command{
	Use:   "user",
	Short: "Manage users",
	Long:  `Commands for creating, updating, and deleting users.`,
}

// credentialCmd represents the credential command
var credentialCmd = &cobra.Command{
	Use:   "credential",
	Short: "Manage credentials",
	Long:  `Commands for creating, updating, and deleting credentials.`,
}

// serviceCmd represents the service command
var serviceCmd = &cobra.Command{
	Use:   "service",
	Short: "Manage services",
	Long:  `Commands for creating, updating, and deleting service configurations.`,
}

func init() {
	// Add subcommands for user
	userCmd.AddCommand(userCreateCmd)
	userCmd.AddCommand(userListCmd)
	userCmd.AddCommand(userUpdateCmd)
	userCmd.AddCommand(userDeleteCmd)

	// Add subcommands for credential
	credentialCmd.AddCommand(credentialCreateCmd)
	credentialCmd.AddCommand(credentialListCmd)
	credentialCmd.AddCommand(credentialUpdateCmd)
	credentialCmd.AddCommand(credentialDeleteCmd)

	// Add subcommands for service
	serviceCmd.AddCommand(serviceCreateCmd)
	serviceCmd.AddCommand(serviceListCmd)
	serviceCmd.AddCommand(serviceUpdateCmd)
	serviceCmd.AddCommand(serviceDeleteCmd)
}

// User subcommands
var userCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new user",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Creating a new user...")
		// Implementation to be added
	},
}

var userListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all users",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Listing all users...")
		// Implementation to be added
	},
}

var userUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update a user",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Updating a user...")
		// Implementation to be added
	},
}

var userDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a user",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Deleting a user...")
		// Implementation to be added
	},
}

// Credential subcommands
var credentialCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new credential",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Creating a new credential...")
		// Implementation to be added
	},
}

var credentialListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all credentials",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Listing all credentials...")
		// Implementation to be added
	},
}

var credentialUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update a credential",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Updating a credential...")
		// Implementation to be added
	},
}

var credentialDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a credential",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Deleting a credential...")
		// Implementation to be added
	},
}

// Service subcommands
var serviceCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new service",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Creating a new service...")
		// Implementation to be added
	},
}

var serviceListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all services",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Listing all services...")
		// Implementation to be added
	},
}

var serviceUpdateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update a service",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Updating a service...")
		// Implementation to be added
	},
}

var serviceDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a service",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Deleting a service...")
		// Implementation to be added
	},
}
