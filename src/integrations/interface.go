package integrations

import (
	"context"
	"time"
)

// Integration defines the base interface that all integrations must implement
type Integration interface {
	// GetName returns the name of the integration
	GetName() string
	
	// Initialize sets up the integration with the necessary configuration
	Initialize(config map[string]interface{}) error
	
	// Validate checks if the integration is properly configured
	Validate() error
	
	// GetType returns the type of the integration (e.g., "github", "gitlab", "slack", etc.)
	GetType() string
}
