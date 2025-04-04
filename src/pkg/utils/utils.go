package utils

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

var logLevel string

// SetLogLevel sets the logging level
func SetLogLevel(level string) {
	logLevel = level
}

// InitConfig initializes the configuration
func InitConfig(cfgFile string) error {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("error getting home directory: %w", err)
		}

		viper.AddConfigPath(filepath.Join(home, ".myproject"))
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
	}

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// Config file not found; ignore error if desired
			return nil
		}
		return fmt.Errorf("error reading config file: %w", err)
	}

	return nil
}
