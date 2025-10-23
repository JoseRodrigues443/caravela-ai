package database

import (
	"encoding/json"
	"time"
)

// LocalUser represents a user of the local system
type LocalUser struct {
	ID           int64      `json:"id"`
	Username     string     `json:"username"`
	Email        string     `json:"email"`
	PasswordHash string     `json:"-"` // Never expose password hash in JSON
	IsActive     bool       `json:"is_active"`
	LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// Service represents an external service instance configuration
type Service struct {
	ID          int64     `json:"id"`
	Type        string    `json:"type"` // The integration type (e.g., "github", "gitlab", "slack")
	Name        string    `json:"name"` // Instance name (e.g., "GitHub Production", "GitHub Staging")
	Description string    `json:"description"`
	Endpoint    string    `json:"endpoint"`
	Active      bool      `json:"active"`
	Config      []byte    `json:"config"` // JSON encoded configuration
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ServiceConfig represents the configuration for a service instance
type ServiceConfig struct {
	Settings map[string]interface{} `json:"settings"`
}

// GetConfig decodes the service configuration
func (s *Service) GetConfig() (*ServiceConfig, error) {
	var config ServiceConfig
	if err := json.Unmarshal(s.Config, &config); err != nil {
		return nil, err
	}
	return &config, nil
}

// SetConfig encodes and sets the service configuration
func (s *Service) SetConfig(config *ServiceConfig) error {
	data, err := json.Marshal(config)
	if err != nil {
		return err
	}
	s.Config = data
	return nil
}

// Credential represents stored credentials for service instances
type Credential struct {
	ID          int64     `json:"id"`
	ServiceID   int64     `json:"service_id"`  // References specific service instance
	Name        string    `json:"name"`        // Name for this credential set
	Description string    `json:"description"` // Optional description
	SecretData  []byte    `json:"secret_data"` // Encrypted credentials data
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CredentialData represents the decrypted credential data
type CredentialData struct {
	Credentials map[string]string `json:"credentials"` // Key-value pairs of credentials
}

// AISettings represents AI configuration settings
type AISettings struct {
	ID        int64     `json:"id"`
	AllowAI   bool      `json:"allow_ai"`  // Whether AI features are enabled
	Blacklist []string  `json:"blacklist"` // List of integration types that are blacklisted from AI
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// DataStore defines the interface for database operations
type DataStore interface {
	// User operations
	GetUserByID(id int64) (*LocalUser, error)
	GetUserByUsername(username string) (*LocalUser, error)
	CreateUser(user *LocalUser) error
	UpdateUser(user *LocalUser) error
	DeleteUser(id int64) error

	// Service operations
	GetServices() ([]Service, error)
	GetServicesByType(serviceType string) ([]Service, error)
	GetServiceByID(id int64) (*Service, error)
	CreateService(service *Service) error
	UpdateService(service *Service) error
	DeleteService(id int64) error

	// Credential operations
	GetCredentialsByServiceID(serviceID int64) ([]Credential, error)
	GetCredentialByID(id int64) (*Credential, error)
	CreateCredential(cred *Credential) error
	UpdateCredential(cred *Credential) error
	DeleteCredential(id int64) error

	// AI Settings operations
	GetAISettings() (*AISettings, error)
	CreateAISettings(settings *AISettings) error
	UpdateAISettings(settings *AISettings) error
}
