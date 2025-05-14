package service

import (
	"caravela-ai/src/core/database"
	"caravela-ai/src/integrations"
	"caravela-ai/src/pipeline"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"sync"
	"time"
)

// Manager handles service lifecycle and pipeline execution
type Manager struct {
	db database.DataStore
	mu sync.RWMutex
}

// NewManager creates a new service manager
func NewManager(db database.DataStore) *Manager {
	return &Manager{
		db: db,
	}
}

// CreateService creates a new service
func (m *Manager) CreateService(service *database.Service) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Validate service data
	if err := validateService(service); err != nil {
		return fmt.Errorf("invalid service data: %w", err)
	}

	// Create the service in the database
	if err := m.db.CreateService(service); err != nil {
		return fmt.Errorf("failed to create service: %w", err)
	}

	return nil
}

// GetActiveServices returns all active services
func (m *Manager) GetActiveServices() ([]database.Service, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Get all services from the database
	services, err := m.db.GetServices()
	if err != nil {
		return nil, fmt.Errorf("failed to get services: %w", err)
	}

	// Filter active services
	activeServices := make([]database.Service, 0)
	for _, service := range services {
		if service.Active {
			activeServices = append(activeServices, service)
		}
	}

	return activeServices, nil
}

// ExecutePipelines executes pipelines for all active services
func (m *Manager) ExecutePipelines() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Get active services
	activeServices, err := m.GetActiveServices()
	if err != nil {
		return fmt.Errorf("failed to get active services: %w", err)
	}

	// Convert services to integrations
	integrationList := make([]integrations.Integration, 0, len(activeServices))
	for _, service := range activeServices {
		integration, err := m.createIntegration(&service)
		if err != nil {
			return fmt.Errorf("failed to create integration for service %s: %w", service.Name, err)
		}
		integrationList = append(integrationList, integration)
	}

	// Create and configure pipeline
	p := pipeline.NewPipeline(
		integrationList,
		100,           // batch size
		5*time.Minute, // timeout
	)

	// Define data types to collect
	dataTypes := []pipeline.DataType{
		pipeline.TypeUser,
		pipeline.TypeIssue,
		pipeline.TypePullRequest,
		pipeline.TypeWorkItem,
		pipeline.TypeNotification,
		pipeline.TypeMessage,
		pipeline.TypeChannel,
	}

	// Start data collection
	ctx := context.Background()
	results := p.CollectData(ctx, dataTypes)

	// Process results
	var failures []error
	for result := range results {
		if result.Error != nil {
			failures = append(failures, fmt.Errorf("pipeline for source %s failed: %w", result.Source, result.Error))
		}
		// TODO: Process successful data collection
		// This would typically involve:
		// 1. Storing the data
		// 2. Triggering notifications
		// 3. Updating service status
	}

	if len(failures) > 0 {
		return fmt.Errorf("pipeline execution errors: %v", failures)
	}

	return nil
}

// createIntegration creates an integration instance from a service
func (m *Manager) createIntegration(service *database.Service) (integrations.Integration, error) {
	// Get service configuration
	config, err := service.GetConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to get service config: %w", err)
	}

	// Get credentials for the service
	credentials, err := m.db.GetCredentialsByServiceID(service.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get service credentials: %w", err)
	}

	// Create configuration map merging service config and credentials
	integrationConfig := make(map[string]interface{})

	// Add base service configuration
	if config != nil && config.Settings != nil {
		for k, v := range config.Settings {
			integrationConfig[k] = v
		}
	}

	// Add credentials to the configuration
	for _, cred := range credentials {
		var credData database.CredentialData
		if err := json.Unmarshal(cred.SecretData, &credData); err != nil {
			return nil, fmt.Errorf("failed to unmarshal credential data: %w", err)
		}

		// Add each credential to the config
		for k, v := range credData.Credentials {
			integrationConfig[k] = v
		}
	}

	// Create the appropriate integration based on service type
	// Get the integration type using reflection
	integrationType := integrations.GetIntegrationByName(service.Type)
	if integrationType == nil {
		return nil, fmt.Errorf("unsupported integration type: %s", service.Type)
	}

	// Create a new instance of the integration
	integration, ok := reflect.New(integrationType).Interface().(integrations.Integration)
	if !ok {
		return nil, fmt.Errorf("failed to create integration instance for type: %s", service.Type)
	}

	// Initialize the integration with the merged configuration
	if err := integration.Initialize(integrationConfig); err != nil {
		return nil, fmt.Errorf("failed to initialize integration: %w", err)
	}

	// Validate the integration
	if err := integration.Validate(); err != nil {
		return nil, fmt.Errorf("integration validation failed: %w", err)
	}

	return integration, nil
}

// validateService validates service data
func validateService(service *database.Service) error {
	if service.Name == "" {
		return fmt.Errorf("service name is required")
	}
	if service.Endpoint == "" {
		return fmt.Errorf("service endpoint is required")
	}
	return nil
}
