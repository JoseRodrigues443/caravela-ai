package utils

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Config holds all configuration for our application
type Config struct {
	Database struct {
		Path string `mapstructure:"path"`
	} `mapstructure:"database"`
	Server struct {
		Host string `mapstructure:"host"`
		Port int    `mapstructure:"port"`
		TLS  struct {
			Enabled bool   `mapstructure:"enabled"`
			CertFile string `mapstructure:"cert_file"`
			KeyFile  string `mapstructure:"key_file"`
		} `mapstructure:"tls"`
	} `mapstructure:"server"`
	Security struct {
		EncryptionKey string `mapstructure:"encryption_key"`
	} `mapstructure:"security"`
}

// GlobalConfig is the global configuration instance
var GlobalConfig Config

// InitConfig initializes the configuration from a file
func InitConfig(cfgFile string) error {
	var err error

	// Set defaults
	viper.SetDefault("database.path", filepath.Join(getUserHomeDir(), ".myproject", "myproject.db"))
	viper.SetDefault("server.host", "localhost")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.tls.enabled", false)

	// Set configuration name and type
	viper.SetConfigName(".myproject")
	viper.SetConfigType("yaml")

	// Search for configuration in standard locations
	viper.AddConfigPath(getUserHomeDir())
	viper.AddConfigPath(".")
	viper.AddConfigPath("./configs")

	// If a specific config file is provided, use it
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	}

	// Read configuration
	if err = viper.ReadInConfig(); err != nil {
		// If config file not found, create a default one
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			err = createDefaultConfig()
			if err != nil {
				return fmt.Errorf("failed to create default config: %w", err)
			}
			if err = viper.ReadInConfig(); err != nil {
				return fmt.Errorf("failed to read newly created config: %w", err)
			}
		} else {
			return fmt.Errorf("failed to read config: %w", err)
		}
	}

	// Unmarshal configuration into struct
	if err = viper.Unmarshal(&GlobalConfig); err != nil {
		return fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return nil
}

// createDefaultConfig creates a default configuration file
func createDefaultConfig() error {
	configPath := filepath.Join(getUserHomeDir(), ".myproject.yaml")
	
	// Create directory for database if it doesn't exist
	dbDir := filepath.Join(getUserHomeDir(), ".myproject")
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return fmt.Errorf("failed to create database directory: %w", err)
	}

	// Default configuration content
	defaultConfig := `# MyProject Configuration

database:
  path: "~/.myproject/myproject.db"

server:
  host: "localhost"
  port: 8080
  tls:
    enabled: false
    cert_file: ""
    key_file: ""

security:
  encryption_key: ""  # Generate and set a strong encryption key
`

	// Write configuration file
	if err := os.WriteFile(configPath, []byte(defaultConfig), 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	Info("Created default configuration file at: %s", configPath)
	Warn("Please set a strong encryption key in the configuration file")

	return nil
}

// getUserHomeDir returns the user's home directory
func getUserHomeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		Errorf("Failed to get user home directory: %v", err)
		return "."
	}
	return home
}

// GetConfig returns the global configuration
func GetConfig() *Config {
	return &GlobalConfig
}