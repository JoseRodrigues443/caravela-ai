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

// IntegrationSettings represents the settings for an integration instance
type IntegrationSettings struct {
	ID              int64      `json:"id"`
	ServiceID       int64      `json:"service_id"`                  // References the service instance
	FetchInterval   string     `json:"fetch_interval"`              // e.g., "2h", "1h", "30m", "1d"
	Enabled         bool       `json:"enabled"`                     // Whether automatic fetching is enabled
	CustomSettings  []byte     `json:"custom_settings"`             // JSON encoded integration-specific settings
	LastFetchTime   *time.Time `json:"last_fetch_time,omitempty"`   // Timestamp of last fetch
	LastFetchStatus string     `json:"last_fetch_status,omitempty"` // "success", "error", "running"
	LastFetchError  string     `json:"last_fetch_error,omitempty"`  // Error message if last fetch failed
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// IntegrationCustomSettings represents the custom settings for an integration
type IntegrationCustomSettings struct {
	Settings map[string]interface{} `json:"settings"`
}

// GetCustomSettings decodes the integration custom settings
func (is *IntegrationSettings) GetCustomSettings() (*IntegrationCustomSettings, error) {
	var settings IntegrationCustomSettings
	if len(is.CustomSettings) == 0 {
		return &IntegrationCustomSettings{Settings: make(map[string]interface{})}, nil
	}
	if err := json.Unmarshal(is.CustomSettings, &settings); err != nil {
		return nil, err
	}
	return &settings, nil
}

// SetCustomSettings encodes and sets the integration custom settings
func (is *IntegrationSettings) SetCustomSettings(settings *IntegrationCustomSettings) error {
	data, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	is.CustomSettings = data
	return nil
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

	// Integration Settings operations
	GetIntegrationSettings(serviceID int64) (*IntegrationSettings, error)
	GetAllIntegrationSettings() ([]IntegrationSettings, error)
	CreateIntegrationSettings(settings *IntegrationSettings) error
	UpdateIntegrationSettings(settings *IntegrationSettings) error
	DeleteIntegrationSettings(serviceID int64) error
	GetIntegrationSettingsForScheduling() ([]IntegrationSettings, error) // Get all enabled settings that need scheduling

	// Generic Store operations
	GetStore() *Store

	// Dev Mode operations
	GetTables() ([]string, error)
	GetTableData(tableName string, limit, offset int, filters map[string]string) ([]map[string]interface{}, error)
	GetTableDataCount(tableName string, filters map[string]string) (int, error)

	// Agent workflows (AI-driven multi-integration automation)
	ListAgentWorkflows() ([]AgentWorkflow, error)
	GetAgentWorkflowByID(id int64) (*AgentWorkflow, error)
	CreateAgentWorkflow(w *AgentWorkflow) error
	UpdateAgentWorkflow(w *AgentWorkflow) error
	DeleteAgentWorkflow(id int64) error
	ListAgentWorkflowsForScheduling() ([]AgentWorkflow, error)
	ListAgentWorkflowsAfterFetchForService(serviceID int64) ([]AgentWorkflow, error)
	UpdateAgentWorkflowLastRun(id int64, lastRunAt time.Time, status, errMsg string) error
}

// AgentWorkflow is a user-defined automation: prompts + trigger + allowed services;
// the AI returns a JSON plan of integration actions to execute.
type AgentWorkflow struct {
	ID                 int64      `json:"id"`
	Name               string     `json:"name"`
	Description        string     `json:"description"`
	Enabled            bool       `json:"enabled"`
	SourceServiceID    *int64     `json:"source_service_id,omitempty"`
	TargetServiceID    *int64     `json:"target_service_id,omitempty"`
	Trigger            string     `json:"trigger"` // manual | interval | after_fetch
	RunInterval        string     `json:"run_interval"`
	SystemPrompt       string     `json:"system_prompt"`
	UserPromptTemplate string     `json:"user_prompt_template"`
	AllowedServiceIDs  []int64    `json:"allowed_service_ids"`
	LastRunAt          *time.Time `json:"last_run_at,omitempty"`
	LastRunStatus      string     `json:"last_run_status,omitempty"`
	LastRunError       string     `json:"last_run_error,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}
