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

	// Import integrations to ensure they register themselves
	_ "caravela-ai/src/integrations/ai"
	_ "caravela-ai/src/integrations/cursorapp"
	_ "caravela-ai/src/integrations/gilab"
	_ "caravela-ai/src/integrations/github"
	_ "caravela-ai/src/integrations/gmail"
	_ "caravela-ai/src/integrations/jira"
	_ "caravela-ai/src/integrations/mcp"
	_ "caravela-ai/src/integrations/n8n"
	_ "caravela-ai/src/integrations/slack"
	_ "caravela-ai/src/integrations/spotifydesktop"
	_ "caravela-ai/src/integrations/zappier"
)

// Manager handles service lifecycle and pipeline execution
type Manager struct {
	db    database.DataStore
	store *database.Store
	mu    sync.RWMutex
}

// NewManager creates a new service manager
func NewManager(db database.DataStore) *Manager {
	return &Manager{
		db:    db,
		store: db.(*database.SQLiteStore).GetStore(),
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
func (m *Manager) ExecutePipelines(ctx context.Context, dryRun bool) error {
	// Get active services
	services, err := m.GetActiveServices()
	if err != nil {
		return fmt.Errorf("failed to get active services: %w", err)
	}

	// Create integrations for each service
	integrations := make([]integrations.Integration, 0, len(services))
	for _, service := range services {
		integration, err := m.createIntegration(service)
		if err != nil {
			return fmt.Errorf("failed to create integration for service %s: %w", service.Name, err)
		}
		// Set dry run mode on the integration
		integration.SetDryRun(dryRun)
		integrations = append(integrations, integration)
	}

	// Create and execute pipeline
	p := pipeline.NewPipeline(integrations, 100, 5*time.Minute)
	dataTypes := []pipeline.DataType{
		pipeline.TypeUser,
		pipeline.TypeIssue,
		pipeline.TypePullRequest,
		pipeline.TypeWorkItem,
		pipeline.TypeNotification,
		pipeline.TypeMessage,
		pipeline.TypeChannel,
	}

	results := p.CollectData(ctx, dataTypes)

	// Process results and store in database
	var failures []error
	var collected int
	var stats = make(map[string]int) // Track collection statistics

	for result := range results {
		if result.Error != nil {
			failures = append(failures, fmt.Errorf("pipeline for source %s failed: %w", result.Source, result.Error))
			continue
		}

		collected++

		// Track statistics
		key := fmt.Sprintf("%s_%s", result.Source, result.Type)
		stats[key]++

		// Store data in database (including dry-run data for testing/demo purposes)
		if err := m.storeCollectedData(result); err != nil {
			failures = append(failures, fmt.Errorf("failed to store data from source %s: %w", result.Source, err))
		}
	}

	// Print collection statistics
	if dryRun && collected > 0 {
		fmt.Println("\n📊 Data Collection Statistics (Fake Data):")
		for key, count := range stats {
			fmt.Printf("   - %s: %d items\n", key, count)
		}
		fmt.Printf("\n   Total items collected: %d\n", collected)
	} else if collected > 0 {
		fmt.Println("\n📊 Data Collection Statistics (Real Data):")
		for key, count := range stats {
			fmt.Printf("   - %s: %d items\n", key, count)
		}
		fmt.Printf("\n   Total items collected: %d\n", collected)
	}

	// Return error if no data was collected
	if collected == 0 && len(failures) > 0 {
		return fmt.Errorf("pipeline execution had %d failures: %v", len(failures), failures)
	}

	return nil
}

// storeCollectedData stores the collected data in the appropriate tables
func (m *Manager) storeCollectedData(result pipeline.CollectedData) error {
	switch result.Type {
	case pipeline.TypeUser:
		if user, ok := result.Data.(*integrations.GenericUser); ok {
			return m.store.StoreUser(user)
		}
	case pipeline.TypeIssue:
		if issue, ok := result.Data.(*integrations.GenericIssue); ok {
			return m.store.StoreIssue(issue)
		}
	case pipeline.TypePullRequest:
		if pr, ok := result.Data.(*integrations.GenericPullRequest); ok {
			return m.store.StorePullRequest(pr)
		}
	case pipeline.TypeWorkItem:
		if item, ok := result.Data.(*integrations.GenericWorkItem); ok {
			return m.store.StoreWorkItem(item)
		}
	case pipeline.TypeNotification:
		if notification, ok := result.Data.(*integrations.GenericNotification); ok {
			return m.store.StoreNotification(notification)
		}
	case pipeline.TypeMessage:
		if message, ok := result.Data.(*integrations.GenericMessage); ok {
			integrations.NormalizeMessageForStorage(message, result.Source)
			return m.store.StoreMessage(message)
		}
	case pipeline.TypeChannel:
		if channel, ok := result.Data.(*integrations.GenericChannel); ok {
			return m.store.StoreChannel(channel)
		}
	default:
		return fmt.Errorf("unknown data type: %s", result.Type)
	}

	return fmt.Errorf("invalid data type conversion for type: %s", result.Type)
}

// Helper functions

func validateService(service *database.Service) error {
	if service.Name == "" {
		return fmt.Errorf("service name is required")
	}
	if service.Type == "" {
		return fmt.Errorf("service type is required")
	}
	if service.Endpoint == "" {
		return fmt.Errorf("service endpoint is required")
	}
	return nil
}

func (m *Manager) createIntegration(service database.Service) (integrations.Integration, error) {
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

	return integration, nil
}
