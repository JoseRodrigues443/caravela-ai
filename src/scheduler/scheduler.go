package scheduler

import (
	"context"
	"fmt"
	"log"
	"reflect"
	"strings"
	"sync"
	"time"

	"caravela-ai/src/core/database"
	"caravela-ai/src/integrations"
)

// Scheduler handles automatic fetching of integration data
type Scheduler struct {
	store           database.DataStore
	wsHub           WebSocketHub // Interface for WebSocket notifications
	onFetchSuccess  FetchSuccessHook
	mu              sync.RWMutex
	running         bool
	stopCh          chan struct{}
	wg              sync.WaitGroup
	fetchQueue      chan FetchRequest
	workers         int
}

// WebSocketHub interface for broadcasting notifications
type WebSocketHub interface {
	BroadcastNotification(notification NotificationMessage)
}

// NotificationMessage represents a real-time notification
type NotificationMessage struct {
	Type      string                 `json:"type"`
	Message   string                 `json:"message"`
	Data      map[string]interface{} `json:"data,omitempty"`
	Timestamp string                 `json:"timestamp"`
}

// FetchRequest represents a request to fetch data from an integration
type FetchRequest struct {
	ServiceID       int64
	IntegrationType string
	Settings        *database.IntegrationSettings
	Service         *database.Service
}

// FetchResult represents the result of a fetch operation
type FetchResult struct {
	ServiceID         int64
	IntegrationType string
	Success           bool
	Error             error
	FetchTime         time.Time
	DataCounts        map[string]int // e.g., {"users": 10, "issues": 25}
}

// FetchSuccessHook is invoked after a successful integration fetch, once settings are persisted.
// Implementations should return quickly; heavy work should run in a new goroutine if needed.
type FetchSuccessHook func(ctx context.Context, result FetchResult)

// NewScheduler creates a new scheduler instance
func NewScheduler(store database.DataStore, wsHub WebSocketHub, workers int) *Scheduler {
	if workers <= 0 {
		workers = 5 // Default to 5 worker goroutines
	}

	return &Scheduler{
		store:      store,
		wsHub:      wsHub,
		workers:    workers,
		fetchQueue: make(chan FetchRequest, 100), // Buffer up to 100 requests
		stopCh:     make(chan struct{}),
	}
}

// SetFetchSuccessHook registers a callback run after each successful fetch (optional).
func (s *Scheduler) SetFetchSuccessHook(hook FetchSuccessHook) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onFetchSuccess = hook
}

// Start begins the scheduler operation
func (s *Scheduler) Start(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		return fmt.Errorf("scheduler is already running")
	}

	s.running = true
	log.Printf("Starting scheduler with %d workers", s.workers)

	// Start worker goroutines
	for i := 0; i < s.workers; i++ {
		s.wg.Add(1)
		go s.worker(ctx, i)
	}

	// Start the main scheduling loop
	s.wg.Add(1)
	go s.schedulingLoop(ctx)

	return nil
}

// Stop gracefully shuts down the scheduler
func (s *Scheduler) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.running {
		return
	}

	log.Println("Stopping scheduler...")
	close(s.stopCh)
	s.running = false

	// Wait for all goroutines to finish
	s.wg.Wait()
	log.Println("Scheduler stopped")
}

// IsRunning returns whether the scheduler is currently running
func (s *Scheduler) IsRunning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.running
}

// schedulingLoop is the main loop that checks for integrations that need fetching
func (s *Scheduler) schedulingLoop(ctx context.Context) {
	defer s.wg.Done()

	ticker := time.NewTicker(30 * time.Second) // Check every 30 seconds
	defer ticker.Stop()

	log.Println("Scheduler main loop started")

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopCh:
			return
		case <-ticker.C:
			if err := s.checkAndScheduleFetches(ctx); err != nil {
				log.Printf("Error checking for scheduled fetches: %v", err)
			}
		}
	}
}

// checkAndScheduleFetches checks for integrations that need fetching and schedules them
func (s *Scheduler) checkAndScheduleFetches(ctx context.Context) error {
	settings, err := s.store.GetIntegrationSettingsForScheduling()
	if err != nil {
		return fmt.Errorf("failed to get integration settings: %w", err)
	}

	now := time.Now()

	for _, setting := range settings {
		shouldFetch, err := s.shouldFetchNow(&setting, now)
		if err != nil {
			log.Printf("Error checking if should fetch for service %d: %v", setting.ServiceID, err)
			continue
		}

		if shouldFetch {
			if err := s.scheduleFetch(ctx, &setting); err != nil {
				log.Printf("Error scheduling fetch for service %d: %v", setting.ServiceID, err)
			}
		}
	}

	return nil
}

// shouldFetchNow determines if an integration should be fetched now
func (s *Scheduler) shouldFetchNow(settings *database.IntegrationSettings, now time.Time) (bool, error) {
	// Skip if currently running
	if settings.LastFetchStatus == "running" {
		return false, nil
	}

	// If never fetched before, fetch now
	if settings.LastFetchTime == nil {
		return true, nil
	}

	// Parse the fetch interval
	interval, err := time.ParseDuration(settings.FetchInterval)
	if err != nil {
		return false, fmt.Errorf("invalid fetch interval %s: %w", settings.FetchInterval, err)
	}

	// Check if enough time has passed since last fetch
	nextFetchTime := settings.LastFetchTime.Add(interval)
	return now.After(nextFetchTime), nil
}

// scheduleFetch schedules a fetch operation for an integration
func (s *Scheduler) scheduleFetch(ctx context.Context, settings *database.IntegrationSettings) error {
	// Get the service information
	service, err := s.store.GetServiceByID(settings.ServiceID)
	if err != nil {
		return fmt.Errorf("failed to get service: %w", err)
	}

	if service == nil {
		return fmt.Errorf("service %d not found", settings.ServiceID)
	}

	// Create fetch request
	request := FetchRequest{
		ServiceID:       settings.ServiceID,
		IntegrationType: service.Type,
		Settings:        settings,
		Service:         service,
	}

	// Try to queue the request (non-blocking)
	select {
	case s.fetchQueue <- request:
		log.Printf("Scheduled fetch for service %d (%s)", service.ID, service.Name)

		// Update status to running
		settings.LastFetchStatus = "running"
		if err := s.store.UpdateIntegrationSettings(settings); err != nil {
			log.Printf("Failed to update fetch status for service %d: %v", settings.ServiceID, err)
		}

		return nil
	default:
		return fmt.Errorf("fetch queue is full, skipping fetch for service %d", settings.ServiceID)
	}
}

// worker processes fetch requests from the queue
func (s *Scheduler) worker(ctx context.Context, workerID int) {
	defer s.wg.Done()

	log.Printf("Worker %d started", workerID)

	for {
		select {
		case <-ctx.Done():
			return
		case <-s.stopCh:
			return
		case request := <-s.fetchQueue:
			log.Printf("🔄 Worker %d starting fetch for service %d (%s) [%s]",
				workerID, request.ServiceID, request.Service.Name, request.IntegrationType)

			// Broadcast fetch start notification
			if s.wsHub != nil {
				s.wsHub.BroadcastNotification(NotificationMessage{
					Type:    "fetch_started",
					Message: fmt.Sprintf("Starting data fetch from %s", request.Service.Name),
					Data: map[string]interface{}{
						"service_id":   request.ServiceID,
						"service_name": request.Service.Name,
						"service_type": request.IntegrationType,
						"worker_id":    workerID,
					},
					Timestamp: time.Now().Format(time.RFC3339),
				})
			}

			result := s.processFetchRequest(ctx, request)
			if err := s.updateFetchResult(result); err != nil {
				log.Printf("❌ Worker %d failed to update fetch result for service %d: %v", workerID, request.ServiceID, err)
			}
		}
	}
}

// processFetchRequest executes a fetch request and returns the result
func (s *Scheduler) processFetchRequest(ctx context.Context, request FetchRequest) FetchResult {
	result := FetchResult{
		ServiceID:       request.ServiceID,
		IntegrationType: request.IntegrationType,
		FetchTime:       time.Now(),
		DataCounts:      make(map[string]int),
	}

	// Get the integration type
	integrationTypeReflect := integrations.GetIntegrationByName(request.IntegrationType)
	if integrationTypeReflect == nil {
		result.Error = fmt.Errorf("unknown integration type: %s", request.IntegrationType)
		return result
	}

	// Create a new instance of the integration
	integrationValue := reflect.New(integrationTypeReflect)
	integration, ok := integrationValue.Interface().(integrations.Integration)
	if !ok {
		result.Error = fmt.Errorf("failed to create integration instance for type: %s", request.IntegrationType)
		return result
	}

	// Get service configuration
	serviceConfig, err := request.Service.GetConfig()
	if err != nil {
		result.Error = fmt.Errorf("failed to get service config: %w", err)
		return result
	}

	// Get credentials for the service
	credentials, err := s.store.GetCredentialsByServiceID(request.ServiceID)
	if err != nil {
		result.Error = fmt.Errorf("failed to get credentials: %w", err)
		return result
	}

	// Merge credentials into config
	config := make(map[string]interface{})
	for k, v := range serviceConfig.Settings {
		config[k] = v
	}

	// Add credentials to config
	if len(credentials) > 0 {
		// Note: In production, you'd decrypt the credentials here
		// For now, we'll assume they're stored in a simple format
		credData := make(map[string]string)
		// This is a simplified credential handling - in production you'd decrypt SecretData
		config["credentials"] = credData
	}

	log.Printf("📋 Initializing %s integration for service %d", request.IntegrationType, request.ServiceID)

	// Initialize the integration
	if err := integration.Initialize(config); err != nil {
		result.Error = fmt.Errorf("failed to initialize integration: %w", err)
		log.Printf("❌ Failed to initialize %s integration: %v", request.IntegrationType, err)
		return result
	}

	// Set dry run to false for scheduled fetches (unless explicitly configured otherwise)
	isDryRun := false
	if dryRunSetting, ok := config["dry_run"].(bool); ok {
		isDryRun = dryRunSetting
	}

	integration.SetDryRun(isDryRun)

	if isDryRun {
		log.Printf("🧪 Running in DRY RUN mode for %s (service %d)", request.IntegrationType, request.ServiceID)
	} else {
		log.Printf("🚀 Running in LIVE mode for %s (service %d)", request.IntegrationType, request.ServiceID)
	}

	// Validate integration
	if err := integration.Validate(); err != nil {
		result.Error = fmt.Errorf("integration validation failed: %w", err)
		log.Printf("❌ Validation failed for %s integration: %v", request.IntegrationType, err)
		return result
	}

	log.Printf("✅ %s integration initialized and validated successfully", request.IntegrationType)

	// Perform the actual data fetching
	if err := s.fetchAllData(ctx, integration, request, &result); err != nil {
		result.Error = err
		return result
	}

	result.Success = true
	return result
}

// integrationLogLabel is used in fetch logs. Integrations often leave Name unset after Initialize;
// fall back to the service display name and type so logs never show a bare "from ...".
func integrationLogLabel(integration integrations.Integration, service *database.Service) string {
	if n := strings.TrimSpace(integration.GetName()); n != "" {
		return n
	}
	if service != nil {
		if n := strings.TrimSpace(service.Name); n != "" {
			return n
		}
		if t := strings.TrimSpace(service.Type); t != "" {
			return t
		}
	}
	if t := strings.TrimSpace(integration.GetType()); t != "" {
		return t
	}
	return "integration"
}

// fetchAllData fetches all types of data from an integration
func (s *Scheduler) fetchAllData(ctx context.Context, integration integrations.Integration, request FetchRequest, result *FetchResult) error {
	store := s.store.GetStore()
	src := integrationLogLabel(integration, request.Service)

	// Fetch users
	log.Printf("👤 Fetching users from %s", src)
	users, err := integration.GetUsers(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch users: %w", err)
	}
	result.DataCounts["users"] = len(users)
	log.Printf("📊 Retrieved %d users", len(users))

	for _, user := range users {
		if err := store.StoreUser(&user); err != nil {
			log.Printf("❌ Failed to store user %s: %v", user.ID, err)
		}
	}

	// Fetch issues
	log.Printf("🎯 Fetching issues from %s", src)
	issues, err := integration.GetIssues(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch issues: %w", err)
	}
	result.DataCounts["issues"] = len(issues)
	log.Printf("📊 Retrieved %d issues", len(issues))

	for _, issue := range issues {
		if err := store.StoreIssue(&issue); err != nil {
			log.Printf("❌ Failed to store issue %s: %v", issue.ID, err)
		}
	}

	// Fetch pull requests
	log.Printf("🔄 Fetching pull requests from %s", src)
	pullRequests, err := integration.GetPullRequests(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch pull requests: %w", err)
	}
	result.DataCounts["pullRequests"] = len(pullRequests)
	log.Printf("📊 Retrieved %d pull requests", len(pullRequests))

	for _, pr := range pullRequests {
		if err := store.StorePullRequest(&pr); err != nil {
			log.Printf("❌ Failed to store pull request %s: %v", pr.ID, err)
		}
	}

	// Fetch work items
	log.Printf("📋 Fetching work items from %s", src)
	workItems, err := integration.GetWorkItems(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch work items: %w", err)
	}
	result.DataCounts["workItems"] = len(workItems)
	log.Printf("📊 Retrieved %d work items", len(workItems))

	for _, item := range workItems {
		if err := store.StoreWorkItem(&item); err != nil {
			log.Printf("❌ Failed to store work item %s: %v", item.ID, err)
		}
	}

	// Fetch notifications
	log.Printf("🔔 Fetching notifications from %s", src)
	notifications, err := integration.GetNotifications(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch notifications: %w", err)
	}
	result.DataCounts["notifications"] = len(notifications)
	log.Printf("📊 Retrieved %d notifications", len(notifications))

	for _, notification := range notifications {
		if err := store.StoreNotification(&notification); err != nil {
			log.Printf("❌ Failed to store notification %s: %v", notification.ID, err)
		}
	}

	// Fetch messages
	log.Printf("💬 Fetching messages from %s", src)
	messages, err := integration.GetMessages(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch messages: %w", err)
	}
	result.DataCounts["messages"] = len(messages)
	log.Printf("📊 Retrieved %d messages", len(messages))

	for _, message := range messages {
		integrations.NormalizeMessageForStorage(&message, integration.GetType())
		if err := store.StoreMessage(&message); err != nil {
			log.Printf("❌ Failed to store message %s: %v", message.ID, err)
		}
	}

	// Fetch channels
	log.Printf("📺 Fetching channels from %s", src)
	channels, err := integration.GetChannels(ctx)
	if err != nil {
		return fmt.Errorf("failed to fetch channels: %w", err)
	}
	result.DataCounts["channels"] = len(channels)
	log.Printf("📊 Retrieved %d channels", len(channels))

	for _, channel := range channels {
		if err := store.StoreChannel(&channel); err != nil {
			log.Printf("❌ Failed to store channel %s: %v", channel.ID, err)
		}
	}

	return nil
}

// updateFetchResult updates the integration settings with the fetch result
func (s *Scheduler) updateFetchResult(result FetchResult) error {
	settings, err := s.store.GetIntegrationSettings(result.ServiceID)
	if err != nil {
		return fmt.Errorf("failed to get integration settings: %w", err)
	}

	if settings == nil {
		return fmt.Errorf("integration settings not found for service %d", result.ServiceID)
	}

	// Update the fetch result
	settings.LastFetchTime = &result.FetchTime

	// Get service details for logging
	service, _ := s.store.GetServiceByID(result.ServiceID)
	serviceName := fmt.Sprintf("Service %d", result.ServiceID)
	if service != nil {
		serviceName = service.Name
	}

	if result.Success {
		settings.LastFetchStatus = "success"
		settings.LastFetchError = ""

		// Calculate total items fetched
		totalItems := 0
		for _, count := range result.DataCounts {
			totalItems += count
		}

		log.Printf("✅ Fetch completed successfully for %s (ID: %d)", serviceName, result.ServiceID)
		log.Printf("📊 Data summary: %+v (Total: %d items)", result.DataCounts, totalItems)

		// Broadcast success notification
		if s.wsHub != nil {
			s.wsHub.BroadcastNotification(NotificationMessage{
				Type:    "fetch_completed",
				Message: fmt.Sprintf("Successfully fetched %d items from %s", totalItems, serviceName),
				Data: map[string]interface{}{
					"service_id":   result.ServiceID,
					"service_name": serviceName,
					"success":      true,
					"data_counts":  result.DataCounts,
					"total_items":  totalItems,
					"fetch_time":   result.FetchTime.Format(time.RFC3339),
				},
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}
	} else {
		settings.LastFetchStatus = "error"
		settings.LastFetchError = result.Error.Error()

		log.Printf("❌ Fetch failed for %s (ID: %d): %v", serviceName, result.ServiceID, result.Error)

		// Broadcast error notification
		if s.wsHub != nil {
			s.wsHub.BroadcastNotification(NotificationMessage{
				Type:    "fetch_failed",
				Message: fmt.Sprintf("Failed to fetch data from %s: %s", serviceName, result.Error.Error()),
				Data: map[string]interface{}{
					"service_id":   result.ServiceID,
					"service_name": serviceName,
					"success":      false,
					"error":        result.Error.Error(),
					"fetch_time":   result.FetchTime.Format(time.RFC3339),
				},
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}
	}

	if err := s.store.UpdateIntegrationSettings(settings); err != nil {
		return err
	}

	s.mu.RLock()
	hook := s.onFetchSuccess
	s.mu.RUnlock()

	if result.Success && hook != nil {
		resCopy := result
		go func() {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("fetch success hook panic: %v", r)
				}
			}()
			ctx, cancel := context.WithTimeout(context.Background(), 12*time.Minute)
			defer cancel()
			hook(ctx, resCopy)
		}()
	}

	return nil
}


// TriggerFetch manually triggers a fetch for a specific service
func (s *Scheduler) TriggerFetch(ctx context.Context, serviceID int64) error {
	settings, err := s.store.GetIntegrationSettings(serviceID)
	if err != nil {
		return fmt.Errorf("failed to get integration settings: %w", err)
	}

	if settings == nil {
		return fmt.Errorf("integration settings not found for service %d", serviceID)
	}

	return s.scheduleFetch(ctx, settings)
}
