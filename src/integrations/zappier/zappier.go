package zappier

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"caravela-ai/src/integrations"
)

// ZapierIntegration implements the Integration interface for Zapier
type ZapierIntegration struct {
	Name        string
	APIKey      string
	BaseURL     string
	WorkspaceID string
	client      *http.Client
	initialized bool
	dryRun      bool
}

// ZapierZap represents a Zapier Zap (automation)
type ZapierZap struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"` // on, off, draft
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	AppIDs      []string  `json:"appIds"`
	FolderID    string    `json:"folderId,omitempty"`
	IsShared    bool      `json:"isShared"`
	OwnerID     string    `json:"ownerId"`
}

// ZapierFolder represents a Zapier folder
type ZapierFolder struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	ParentID  string    `json:"parentId,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	ZapCount  int       `json:"zapCount"`
}

// ZapierApp represents a Zapier connected app
type ZapierApp struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	LogoURL     string    `json:"logoUrl"`
	ConnectedAt time.Time `json:"connectedAt"`
	Status      string    `json:"status"` // connected, disconnected
}

// ZapierAccount represents a Zapier account
type ZapierAccount struct {
	ID             string    `json:"id"`
	Email          string    `json:"email"`
	Name           string    `json:"name"`
	CreatedAt      time.Time `json:"createdAt"`
	Plan           string    `json:"plan"`
	ZapCount       int       `json:"zapCount"`
	ConnectedApps  int       `json:"connectedApps"`
	TasksThisMonth int       `json:"tasksThisMonth"`
	TaskLimit      int       `json:"taskLimit"`
}

// ZapierWorkspace represents a Zapier workspace
type ZapierWorkspace struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
	OwnerID   string    `json:"ownerId"`
	MemberIDs []string  `json:"memberIds"`
}

// ZapierTask represents a Zapier task execution
type ZapierTask struct {
	ID            string          `json:"id"`
	ZapID         string          `json:"zapId"`
	ZapTitle      string          `json:"zapTitle"`
	Status        string          `json:"status"` // success, error, pending
	ExecutedAt    time.Time       `json:"executedAt"`
	TriggerApp    string          `json:"triggerApp"`
	ActionApps    []string        `json:"actionApps"`
	Duration      int             `json:"duration"` // in milliseconds
	ErrorMessage  string          `json:"errorMessage,omitempty"`
	InputData     json.RawMessage `json:"inputData,omitempty"`
	OutputData    json.RawMessage `json:"outputData,omitempty"`
	AttemptNumber int             `json:"attemptNumber"`
	MaxAttempts   int             `json:"maxAttempts"`
}

// ZapierNotification represents a notification from Zapier
type ZapierNotification struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"` // zap_success, zap_error, task_limit_warning, etc.
	ZapID     string    `json:"zapId,omitempty"`
	ZapTitle  string    `json:"zapTitle,omitempty"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"createdAt"`
	IsRead    bool      `json:"isRead"`
	Link      string    `json:"link,omitempty"`
}

// ZapierWebhook represents a Zapier webhook
type ZapierWebhook struct {
	ID          string    `json:"id"`
	URL         string    `json:"url"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createdAt"`
	ZapID       string    `json:"zapId,omitempty"`
	SecretKey   string    `json:"secretKey,omitempty"`
	IsActive    bool      `json:"isActive"`
}

// createHTTPClient creates an HTTP client with sensible timeout values
func createHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        100,
			MaxIdleConnsPerHost: 20,
			IdleConnTimeout:     90 * time.Second,
			TLSHandshakeTimeout: 10 * time.Second,
			DialContext: (&net.Dialer{
				Timeout:   10 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
		},
	}
}

// GetName returns the name of the Zapier integration
func (z *ZapierIntegration) GetName() string {
	return z.Name
}

// Initialize sets up the Zapier integration with the necessary configuration
func (z *ZapierIntegration) Initialize(config map[string]interface{}) error {
	if apiKey, ok := config["api_key"].(string); ok {
		z.APIKey = apiKey
	} else {
		return errors.New("zapier API key is required")
	}

	if baseURL, ok := config["base_url"].(string); ok {
		z.BaseURL = baseURL
	} else {
		z.BaseURL = "https://api.zapier.com/v1"
	}

	if workspaceID, ok := config["workspace_id"].(string); ok {
		z.WorkspaceID = workspaceID
	}

	// Initialize the HTTP client with reasonable timeouts
	z.client = createHTTPClient()
	z.initialized = true

	return nil
}

// GetTasksMetrics fetches metrics about task executions
func (z *ZapierIntegration) GetTasksMetrics(ctx context.Context, period string) (map[string]int, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Validate period
	validPeriods := map[string]bool{
		"day":   true,
		"week":  true,
		"month": true,
		"year":  true,
	}

	if !validPeriods[period] {
		period = "month" // Default to month
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Make the API request
	endpoint := fmt.Sprintf("/metrics/tasks?period=%s", period)
	respBody, err := z.doRequest(ctxWithTimeout, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get tasks metrics: %w", err)
	}

	// Parse the response
	var response map[string]int
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse tasks metrics response: %w", err)
	}

	return response, nil
}

// GetZapMetrics fetches metrics about a specific Zap
func (z *ZapierIntegration) GetZapMetrics(ctx context.Context, zapID string, period string) (map[string]int, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Validate period
	validPeriods := map[string]bool{
		"day":   true,
		"week":  true,
		"month": true,
		"year":  true,
	}

	if !validPeriods[period] {
		period = "month" // Default to month
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Make the API request
	endpoint := fmt.Sprintf("/zaps/%s/metrics?period=%s", zapID, period)
	respBody, err := z.doRequest(ctxWithTimeout, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get zap metrics: %w", err)
	}

	// Parse the response
	var response map[string]int
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse zap metrics response: %w", err)
	}

	return response, nil
}

// GetZapHistory fetches the history of changes for a specific Zap
func (z *ZapierIntegration) GetZapHistory(ctx context.Context, zapID string, limit int) ([]map[string]interface{}, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Limit the number of history items to fetch
	if limit <= 0 || limit > 100 {
		limit = 20 // Default limit
	}

	// Make the API request
	endpoint := fmt.Sprintf("/zaps/%s/history?limit=%d", zapID, limit)
	respBody, err := z.doRequest(ctxWithTimeout, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get zap history: %w", err)
	}

	// Parse the response
	var response struct {
		History []map[string]interface{} `json:"history"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse zap history response: %w", err)
	}

	return response.History, nil
}

// SearchZaps searches for Zaps matching a query
func (z *ZapierIntegration) SearchZaps(ctx context.Context, query string, limit int) ([]ZapierZap, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Limit the number of results to fetch
	if limit <= 0 || limit > 100 {
		limit = 20 // Default limit
	}

	// Make the API request
	endpoint := fmt.Sprintf("/zaps/search?query=%s&limit=%d", query, limit)
	respBody, err := z.doRequest(ctxWithTimeout, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to search zaps: %w", err)
	}

	// Parse the response
	var response struct {
		Zaps []ZapierZap `json:"zaps"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse search zaps response: %w", err)
	}

	return response.Zaps, nil
}

// GetTasksForPeriod fetches tasks executed in a specific time period
func (z *ZapierIntegration) GetTasksForPeriod(ctx context.Context, startTime, endTime time.Time, limit int) ([]ZapierTask, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Limit the number of tasks to fetch
	if limit <= 0 || limit > 100 {
		limit = 20 // Default limit
	}

	// Format times to ISO 8601
	startTimeStr := startTime.Format(time.RFC3339)
	endTimeStr := endTime.Format(time.RFC3339)

	// Make the API request
	endpoint := fmt.Sprintf("/tasks?start=%s&end=%s&limit=%d", startTimeStr, endTimeStr, limit)
	respBody, err := z.doRequest(ctxWithTimeout, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get tasks for period: %w", err)
	}

	// Parse the response
	var response struct {
		Tasks []ZapierTask `json:"tasks"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse tasks for period response: %w", err)
	}

	return response.Tasks, nil
}

// RetryTask retries a failed task
func (z *ZapierIntegration) RetryTask(ctx context.Context, taskID string) error {
	if err := z.Validate(); err != nil {
		return err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Make the API request
	endpoint := fmt.Sprintf("/tasks/%s/retry", taskID)
	_, err := z.doRequest(ctxWithTimeout, "POST", endpoint, nil)
	if err != nil {
		return fmt.Errorf("failed to retry task: %w", err)
	}

	return nil
}

// GetErroredTasks fetches tasks that have errored
func (z *ZapierIntegration) GetErroredTasks(ctx context.Context, limit int) ([]ZapierTask, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Limit the number of tasks to fetch
	if limit <= 0 || limit > 100 {
		limit = 20 // Default limit
	}

	// Make the API request
	endpoint := fmt.Sprintf("/tasks?status=error&limit=%d", limit)
	respBody, err := z.doRequest(ctxWithTimeout, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get errored tasks: %w", err)
	}

	// Parse the response
	var response struct {
		Tasks []ZapierTask `json:"tasks"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse errored tasks response: %w", err)
	}

	return response.Tasks, nil
}

// ShareZapWithUser shares a Zap with another user
func (z *ZapierIntegration) ShareZapWithUser(ctx context.Context, zapID string, userEmail string) error {
	if err := z.Validate(); err != nil {
		return err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Prepare the request body
	requestBody := map[string]string{
		"email": userEmail,
	}

	bodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request body: %w", err)
	}

	// Make the API request
	endpoint := fmt.Sprintf("/zaps/%s/share", zapID)
	_, err = z.doRequest(ctxWithTimeout, "POST", endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("failed to share zap with user: %w", err)
	}

	return nil
}

// GetSharedZaps fetches Zaps that have been shared with the user
func (z *ZapierIntegration) GetSharedZaps(ctx context.Context) ([]ZapierZap, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Make the API request
	respBody, err := z.doRequest(ctxWithTimeout, "GET", "/zaps/shared", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get shared zaps: %w", err)
	}

	// Parse the response
	var response struct {
		Zaps []ZapierZap `json:"zaps"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse shared zaps response: %w", err)
	}

	return response.Zaps, nil
}

// ExportZap exports a Zap as a JSON configuration
func (z *ZapierIntegration) ExportZap(ctx context.Context, zapID string) (map[string]interface{}, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Make the API request
	endpoint := fmt.Sprintf("/zaps/%s/export", zapID)
	respBody, err := z.doRequest(ctxWithTimeout, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to export zap: %w", err)
	}

	// Parse the response
	var exportData map[string]interface{}
	if err := json.Unmarshal(respBody, &exportData); err != nil {
		return nil, fmt.Errorf("failed to parse export zap response: %w", err)
	}

	return exportData, nil
}

// ImportZap imports a Zap from a JSON configuration
func (z *ZapierIntegration) ImportZap(ctx context.Context, zapConfig map[string]interface{}) (string, error) {
	if err := z.Validate(); err != nil {
		return "", err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	// Prepare the request body
	bodyBytes, err := json.Marshal(zapConfig)
	if err != nil {
		return "", fmt.Errorf("failed to marshal zap config: %w", err)
	}

	// Make the API request
	respBody, err := z.doRequest(ctxWithTimeout, "POST", "/zaps/import", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("failed to import zap: %w", err)
	}

	// Parse the response
	var response struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return "", fmt.Errorf("failed to parse import zap response: %w", err)
	}

	return response.ID, nil
}

// CloneZap creates a copy of an existing Zap
func (z *ZapierIntegration) CloneZap(ctx context.Context, zapID string, newTitle string) (string, error) {
	if err := z.Validate(); err != nil {
		return "", err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Prepare the request body
	requestBody := map[string]string{
		"title": newTitle,
	}

	bodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request body: %w", err)
	}

	// Make the API request
	endpoint := fmt.Sprintf("/zaps/%s/clone", zapID)
	respBody, err := z.doRequest(ctxWithTimeout, "POST", endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("failed to clone zap: %w", err)
	}

	// Parse the response
	var response struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return "", fmt.Errorf("failed to parse clone zap response: %w", err)
	}

	return response.ID, nil
}

// GetTaskStats gets statistics about task executions
func (z *ZapierIntegration) GetTaskStats(ctx context.Context) (map[string]int, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Make the API request
	respBody, err := z.doRequest(ctxWithTimeout, "GET", "/stats/tasks", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get task stats: %w", err)
	}

	// Parse the response
	var stats map[string]int
	if err := json.Unmarshal(respBody, &stats); err != nil {
		return nil, fmt.Errorf("failed to parse task stats response: %w", err)
	}

	return stats, nil
}

// TriggerZap manually triggers a Zap with data
func (z *ZapierIntegration) TriggerZap(ctx context.Context, zapID string, data map[string]interface{}) (string, error) {
	if err := z.Validate(); err != nil {
		return "", err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Prepare the request body
	bodyBytes, err := json.Marshal(data)
	if err != nil {
		return "", fmt.Errorf("failed to marshal trigger data: %w", err)
	}

	// Make the API request
	endpoint := fmt.Sprintf("/zaps/%s/trigger", zapID)
	respBody, err := z.doRequest(ctxWithTimeout, "POST", endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("failed to trigger zap: %w", err)
	}

	// Parse the response
	var response struct {
		TaskID string `json:"taskId"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return "", fmt.Errorf("failed to parse trigger zap response: %w", err)
	}

	return response.TaskID, nil
}

// NewZapierIntegration creates a new Zapier integration instance
func NewZapierIntegration(name string) *ZapierIntegration {
	return &ZapierIntegration{
		Name:    name,
		BaseURL: "https://api.zapier.com/v1",
	}
}

// Validate checks if the Zapier integration is properly configured
func (z *ZapierIntegration) Validate() error {
	if !z.initialized {
		return errors.New("integration not initialized")
	}

	if z.APIKey == "" {
		return errors.New("zapier API key is required")
	}

	return nil
}

// GetType returns the type of the integration
func (z *ZapierIntegration) GetType() string {
	return "zapier"
}

// doRequest performs an HTTP request to the Zapier API
func (z *ZapierIntegration) doRequest(ctx context.Context, method, endpoint string, body io.Reader) ([]byte, error) {
	// Create the request URL
	url := fmt.Sprintf("%s%s", z.BaseURL, endpoint)

	// Create a new request with the context
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", z.APIKey))

	// Execute the request
	resp, err := z.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	// Read the response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Check for error responses
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}

// GetZaps fetches all Zaps for the user
func (z *ZapierIntegration) GetZaps(ctx context.Context) ([]ZapierZap, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Make the API request
	respBody, err := z.doRequest(ctxWithTimeout, "GET", "/zaps", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get zaps: %w", err)
	}

	// Parse the response
	var response struct {
		Zaps []ZapierZap `json:"zaps"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse zaps response: %w", err)
	}

	return response.Zaps, nil
}

// GetZapDetails fetches details for a specific Zap
func (z *ZapierIntegration) GetZapDetails(ctx context.Context, zapID string) (*ZapierZap, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Make the API request
	endpoint := fmt.Sprintf("/zaps/%s", zapID)
	respBody, err := z.doRequest(ctxWithTimeout, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get zap details: %w", err)
	}

	// Parse the response
	var zap ZapierZap
	if err := json.Unmarshal(respBody, &zap); err != nil {
		return nil, fmt.Errorf("failed to parse zap details: %w", err)
	}

	return &zap, nil
}

// ToggleZap turns a Zap on or off
func (z *ZapierIntegration) ToggleZap(ctx context.Context, zapID string, enable bool) error {
	if err := z.Validate(); err != nil {
		return err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Prepare the request body
	status := "off"
	if enable {
		status = "on"
	}

	requestBody := map[string]string{
		"status": status,
	}

	bodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request body: %w", err)
	}

	// Make the API request
	endpoint := fmt.Sprintf("/zaps/%s", zapID)
	_, err = z.doRequest(ctxWithTimeout, "PATCH", endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("failed to toggle zap: %w", err)
	}

	return nil
}

// CreateZap creates a new Zap (simplified version, as Zap creation is complex)
func (z *ZapierIntegration) CreateZap(ctx context.Context, title string, description string) (string, error) {
	if err := z.Validate(); err != nil {
		return "", err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Prepare the request body
	requestBody := map[string]string{
		"title":       title,
		"description": description,
		"status":      "draft", // New Zaps are created as drafts
	}

	bodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request body: %w", err)
	}

	// Make the API request
	respBody, err := z.doRequest(ctxWithTimeout, "POST", "/zaps", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create zap: %w", err)
	}

	// Parse the response
	var response struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return "", fmt.Errorf("failed to parse create zap response: %w", err)
	}

	return response.ID, nil
}

// GetFolders fetches all folders for the user
func (z *ZapierIntegration) GetFolders(ctx context.Context) ([]ZapierFolder, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Make the API request
	respBody, err := z.doRequest(ctxWithTimeout, "GET", "/folders", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get folders: %w", err)
	}

	// Parse the response
	var response struct {
		Folders []ZapierFolder `json:"folders"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse folders response: %w", err)
	}

	return response.Folders, nil
}

// CreateFolder creates a new folder
func (z *ZapierIntegration) CreateFolder(ctx context.Context, name string, parentID string) (string, error) {
	if err := z.Validate(); err != nil {
		return "", err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Prepare the request body
	requestBody := map[string]string{
		"name": name,
	}

	if parentID != "" {
		requestBody["parentId"] = parentID
	}

	bodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request body: %w", err)
	}

	// Make the API request
	respBody, err := z.doRequest(ctxWithTimeout, "POST", "/folders", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create folder: %w", err)
	}

	// Parse the response
	var response struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return "", fmt.Errorf("failed to parse create folder response: %w", err)
	}

	return response.ID, nil
}

// GetConnectedApps fetches all connected apps for the user
func (z *ZapierIntegration) GetConnectedApps(ctx context.Context) ([]ZapierApp, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Make the API request
	respBody, err := z.doRequest(ctxWithTimeout, "GET", "/apps", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get connected apps: %w", err)
	}

	// Parse the response
	var response struct {
		Apps []ZapierApp `json:"apps"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse connected apps response: %w", err)
	}

	return response.Apps, nil
}

// GetAppDetails fetches details for a specific app
func (z *ZapierIntegration) GetAppDetails(ctx context.Context, appID string) (*ZapierApp, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Make the API request
	endpoint := fmt.Sprintf("/apps/%s", appID)
	respBody, err := z.doRequest(ctxWithTimeout, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get app details: %w", err)
	}

	// Parse the response
	var app ZapierApp
	if err := json.Unmarshal(respBody, &app); err != nil {
		return nil, fmt.Errorf("failed to parse app details: %w", err)
	}

	return &app, nil
}

// GetAccountInfo fetches information about the user's account
func (z *ZapierIntegration) GetAccountInfo(ctx context.Context) (*ZapierAccount, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Make the API request
	respBody, err := z.doRequest(ctxWithTimeout, "GET", "/account", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get account info: %w", err)
	}

	// Parse the response
	var account ZapierAccount
	if err := json.Unmarshal(respBody, &account); err != nil {
		return nil, fmt.Errorf("failed to parse account info: %w", err)
	}

	return &account, nil
}

// GetWorkspaces fetches all workspaces for the user
func (z *ZapierIntegration) GetWorkspaces(ctx context.Context) ([]ZapierWorkspace, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Make the API request
	respBody, err := z.doRequest(ctxWithTimeout, "GET", "/workspaces", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get workspaces: %w", err)
	}

	// Parse the response
	var response struct {
		Workspaces []ZapierWorkspace `json:"workspaces"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse workspaces response: %w", err)
	}

	return response.Workspaces, nil
}

// GetWorkspaceMembers fetches members of a specific workspace
func (z *ZapierIntegration) GetWorkspaceMembers(ctx context.Context, workspaceID string) ([]string, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// If no workspace ID is provided, use the default one
	if workspaceID == "" {
		workspaceID = z.WorkspaceID
	}

	if workspaceID == "" {
		return nil, errors.New("workspace ID is required")
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Make the API request
	endpoint := fmt.Sprintf("/workspaces/%s/members", workspaceID)
	respBody, err := z.doRequest(ctxWithTimeout, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get workspace members: %w", err)
	}

	// Parse the response
	var response struct {
		MemberIDs []string `json:"memberIds"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse workspace members response: %w", err)
	}

	return response.MemberIDs, nil
}

// GetRecentTasks fetches recent task executions
func (z *ZapierIntegration) GetRecentTasks(ctx context.Context, limit int) ([]ZapierTask, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Limit the number of tasks to fetch
	if limit <= 0 || limit > 100 {
		limit = 20 // Default limit
	}

	// Make the API request
	endpoint := fmt.Sprintf("/tasks?limit=%d", limit)
	respBody, err := z.doRequest(ctxWithTimeout, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get recent tasks: %w", err)
	}

	// Parse the response
	var response struct {
		Tasks []ZapierTask `json:"tasks"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse tasks response: %w", err)
	}

	return response.Tasks, nil
}

// GetZapTasks fetches task executions for a specific Zap
func (z *ZapierIntegration) GetZapTasks(ctx context.Context, zapID string, limit int) ([]ZapierTask, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Limit the number of tasks to fetch
	if limit <= 0 || limit > 100 {
		limit = 20 // Default limit
	}

	// Make the API request
	endpoint := fmt.Sprintf("/zaps/%s/tasks?limit=%d", zapID, limit)
	respBody, err := z.doRequest(ctxWithTimeout, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get zap tasks: %w", err)
	}

	// Parse the response
	var response struct {
		Tasks []ZapierTask `json:"tasks"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse zap tasks response: %w", err)
	}

	return response.Tasks, nil
}

// GetTaskDetails fetches details for a specific task
func (z *ZapierIntegration) GetTaskDetails(ctx context.Context, taskID string) (*ZapierTask, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Make the API request
	endpoint := fmt.Sprintf("/tasks/%s", taskID)
	respBody, err := z.doRequest(ctxWithTimeout, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get task details: %w", err)
	}

	// Parse the response
	var task ZapierTask
	if err := json.Unmarshal(respBody, &task); err != nil {
		return nil, fmt.Errorf("failed to parse task details: %w", err)
	}

	return &task, nil
}

// GetZapierNotifications fetches recent notifications
func (z *ZapierIntegration) GetZapierNotifications(ctx context.Context, limit int) ([]ZapierNotification, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Limit the number of notifications to fetch
	if limit <= 0 || limit > 100 {
		limit = 20 // Default limit
	}

	// Make the API request
	endpoint := fmt.Sprintf("/notifications?limit=%d", limit)
	respBody, err := z.doRequest(ctxWithTimeout, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get notifications: %w", err)
	}

	// Parse the response
	var response struct {
		Notifications []ZapierNotification `json:"notifications"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse notifications response: %w", err)
	}

	return response.Notifications, nil
}

// MarkNotificationAsRead marks a notification as read
func (z *ZapierIntegration) MarkNotificationAsRead(ctx context.Context, notificationID string) error {
	if err := z.Validate(); err != nil {
		return err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Prepare the request body
	requestBody := map[string]bool{
		"isRead": true,
	}

	bodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request body: %w", err)
	}

	// Make the API request
	endpoint := fmt.Sprintf("/notifications/%s", notificationID)
	_, err = z.doRequest(ctxWithTimeout, "PATCH", endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("failed to mark notification as read: %w", err)
	}

	return nil
}

// CreateWebhook creates a new webhook
func (z *ZapierIntegration) CreateWebhook(ctx context.Context, description string) (*ZapierWebhook, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Prepare the request body
	requestBody := map[string]string{
		"description": description,
	}

	bodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request body: %w", err)
	}

	// Make the API request
	respBody, err := z.doRequest(ctxWithTimeout, "POST", "/webhooks", bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create webhook: %w", err)
	}

	// Parse the response
	var webhook ZapierWebhook
	if err := json.Unmarshal(respBody, &webhook); err != nil {
		return nil, fmt.Errorf("failed to parse webhook response: %w", err)
	}

	return &webhook, nil
}

// GetWebhooks fetches all webhooks for the user
func (z *ZapierIntegration) GetWebhooks(ctx context.Context) ([]ZapierWebhook, error) {
	if err := z.Validate(); err != nil {
		return nil, err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Make the API request
	respBody, err := z.doRequest(ctxWithTimeout, "GET", "/webhooks", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get webhooks: %w", err)
	}

	// Parse the response
	var response struct {
		Webhooks []ZapierWebhook `json:"webhooks"`
	}
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, fmt.Errorf("failed to parse webhooks response: %w", err)
	}

	return response.Webhooks, nil
}

// DeleteWebhook deletes a webhook
func (z *ZapierIntegration) DeleteWebhook(ctx context.Context, webhookID string) error {
	if err := z.Validate(); err != nil {
		return err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Make the API request
	endpoint := fmt.Sprintf("/webhooks/%s", webhookID)
	_, err := z.doRequest(ctxWithTimeout, "DELETE", endpoint, nil)
	if err != nil {
		return fmt.Errorf("failed to delete webhook: %w", err)
	}

	return nil
}

// TestWebhook sends a test request to a webhook
func (z *ZapierIntegration) TestWebhook(ctx context.Context, webhookID string, payload map[string]interface{}) error {
	if err := z.Validate(); err != nil {
		return err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Prepare the request body
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	// Make the API request
	endpoint := fmt.Sprintf("/webhooks/%s/test", webhookID)
	_, err = z.doRequest(ctxWithTimeout, "POST", endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("failed to test webhook: %w", err)
	}

	return nil
}

// MoveZapToFolder moves a Zap to a folder
func (z *ZapierIntegration) MoveZapToFolder(ctx context.Context, zapID string, folderID string) error {
	if err := z.Validate(); err != nil {
		return err
	}

	// Create a timeout context for the API call
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Prepare the request body
	requestBody := map[string]string{
		"folderId": folderID,
	}

	bodyBytes, err := json.Marshal(requestBody)
	if err != nil {
		return fmt.Errorf("failed to marshal request body: %w", err)
	}

	// Make the API request
	endpoint := fmt.Sprintf("/zaps/%s", zapID)
	_, err = z.doRequest(ctxWithTimeout, "PATCH", endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return fmt.Errorf("failed to move zap to folder: %w", err)
	}

	return nil
}

// Interface implementations for the Integration interface

// SetDryRun sets the dry run mode for testing
func (z *ZapierIntegration) SetDryRun(dryRun bool) {
	z.dryRun = dryRun
}

// GetSchema returns the configuration schema for Zapier integration
func (z *ZapierIntegration) GetSchema() integrations.IntegrationSchema {
	return integrations.IntegrationSchema{
		Type:        "zapier",
		Name:        "Zapier",
		Description: "Connect to Zapier to track automations, tasks, and workflows",
		Category:    integrations.IntegrationCategoryAutomation,
		Fields: []integrations.IntegrationField{
			{
				Name:        "base_url",
				Label:       "Base URL",
				Type:        "string",
				Required:    false,
				Description: "Zapier API base URL",
				Default:     "https://api.zapier.com/v1",
			},
			{
				Name:        "workspace_id",
				Label:       "Workspace ID",
				Type:        "string",
				Required:    false,
				Description: "Zapier workspace ID (optional)",
			},
		},
		Credentials: []integrations.IntegrationCredential{
			{
				Name:        "api_key",
				Label:       "API Key",
				Type:        "password",
				Required:    true,
				Description: "Your Zapier API key",
			},
		},
	}
}

// GetUsers implements the Integration interface
func (z *ZapierIntegration) GetUsers(ctx context.Context) ([]integrations.GenericUser, error) {
	// Zapier doesn't have a traditional user concept
	return []integrations.GenericUser{}, nil
}

// GetIssues implements the Integration interface
func (z *ZapierIntegration) GetIssues(ctx context.Context) ([]integrations.GenericIssue, error) {
	// Zapier doesn't have issues
	return []integrations.GenericIssue{}, nil
}

// GetPullRequests implements the Integration interface
func (z *ZapierIntegration) GetPullRequests(ctx context.Context) ([]integrations.GenericPullRequest, error) {
	// Zapier doesn't have pull requests
	return []integrations.GenericPullRequest{}, nil
}

// GetWorkItems implements the Integration interface
func (z *ZapierIntegration) GetWorkItems(ctx context.Context) ([]integrations.GenericWorkItem, error) {
	// Convert Zapier tasks to work items
	tasks, err := z.GetRecentTasks(ctx, 50)
	if err != nil {
		return nil, err
	}

	result := make([]integrations.GenericWorkItem, len(tasks))
	for i, task := range tasks {
		result[i] = integrations.GenericWorkItem{
			ID:          task.ID,
			Type:        "task",
			Title:       task.ZapTitle,
			Description: fmt.Sprintf("Task execution for %s", task.ZapTitle),
			Status:      task.Status,
			CreatedAt:   task.ExecutedAt.Format(time.RFC3339),
			Source:      "zapier",
			Metadata: map[string]string{
				"zap_id":         task.ZapID,
				"trigger_app":    task.TriggerApp,
				"duration_ms":    fmt.Sprintf("%d", task.Duration),
				"attempt_number": fmt.Sprintf("%d", task.AttemptNumber),
			},
		}
	}

	return result, nil
}

// GetNotifications implements the Integration interface
func (z *ZapierIntegration) GetNotifications(ctx context.Context) ([]integrations.GenericNotification, error) {
	notifications, err := z.GetZapierNotifications(ctx, 50)
	if err != nil {
		return nil, err
	}

	result := make([]integrations.GenericNotification, len(notifications))
	for i, notification := range notifications {
		result[i] = integrations.GenericNotification{
			ID:        notification.ID,
			Type:      notification.Type,
			Title:     notification.ZapTitle,
			Content:   notification.Message,
			CreatedAt: notification.CreatedAt.Format(time.RFC3339),
			URL:       notification.Link,
			IsRead:    notification.IsRead,
			Source:    "zapier",
			Metadata: map[string]string{
				"zap_id": notification.ZapID,
			},
		}
	}

	return result, nil
}

// GetMessages implements the Integration interface
func (z *ZapierIntegration) GetMessages(ctx context.Context) ([]integrations.GenericMessage, error) {
	// Zapier doesn't have messages
	return []integrations.GenericMessage{}, nil
}

// GetChannels implements the Integration interface
func (z *ZapierIntegration) GetChannels(ctx context.Context) ([]integrations.GenericChannel, error) {
	// Zapier doesn't have channels
	return []integrations.GenericChannel{}, nil
}

// GetDefaultSettings returns default settings for Zapier integration
func (z *ZapierIntegration) GetDefaultSettings() integrations.IntegrationSettings {
	return integrations.IntegrationSettings{
		FetchInterval:  "1h", // Zapier automation monitoring
		Enabled:        true,
		CustomSettings: make(map[string]interface{}),
	}
}

// GetSettingsSchema returns the schema for Zapier-specific settings
func (z *ZapierIntegration) GetSettingsSchema() integrations.IntegrationSettingsSchema {
	return integrations.IntegrationSettingsSchema{
		DefaultFetchInterval: "1h",
		FetchIntervalOptions: []integrations.FetchIntervalOption{
			{Value: "15m", Label: "Every 15 minutes"},
			{Value: "30m", Label: "Every 30 minutes"},
			{Value: "1h", Label: "Every hour"},
			{Value: "2h", Label: "Every 2 hours"},
			{Value: "6h", Label: "Every 6 hours"},
			{Value: "12h", Label: "Every 12 hours"},
		},
		CustomFields: []integrations.IntegrationSettingsField{
			{
				Name:        "includeSharedZaps",
				Label:       "Include Shared Zaps",
				Type:        "boolean",
				Required:    false,
				Description: "Include shared Zaps in monitoring",
				Default:     true,
			},
		},
	}
}

// ValidateSettings validates Zapier-specific settings
func (z *ZapierIntegration) ValidateSettings(settings map[string]interface{}) error {
	if includeShared, ok := settings["includeSharedZaps"]; ok {
		if _, isBool := includeShared.(bool); !isBool {
			return errors.New("includeSharedZaps must be a boolean")
		}
	}
	return nil
}

// GetActions returns the list of actions supported by Zapier integration
func (z *ZapierIntegration) GetActions() []integrations.IntegrationAction {
	return []integrations.IntegrationAction{
		{
			ID:          "trigger_webhook",
			Name:        "Trigger Webhook",
			Description: "Trigger a Zapier webhook with custom data",
			Category:    "custom",
			EntityTypes: []string{"GenericMessage", "GenericNotification", "GenericIssue"},
			Parameters: []integrations.ActionParameter{
				{
					Name:        "webhook_url",
					Label:       "Webhook URL",
					Type:        "url",
					Required:    true,
					Description: "Zapier webhook URL",
					Placeholder: "https://hooks.zapier.com/hooks/catch/...",
				},
				{
					Name:        "data",
					Label:       "Data",
					Type:        "json",
					Required:    true,
					Description: "JSON data to send to webhook",
				},
			},
		},
	}
}

// ExecuteAction executes an action for Zapier integration
func (z *ZapierIntegration) ExecuteAction(ctx context.Context, actionID string, params map[string]interface{}) (*integrations.ActionResult, error) {
	if err := z.Validate(); err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("Integration not validated: %v", err),
		}, nil
	}

	if z.dryRun {
		return &integrations.ActionResult{
			Success: true,
			Message: fmt.Sprintf("[DRY RUN] Would execute action '%s'", actionID),
			Data:    map[string]interface{}{"action": actionID, "params": params},
		}, nil
	}

	switch actionID {
	case "trigger_webhook":
		return z.triggerWebhook(ctx, params)
	default:
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("Unknown action: %s", actionID),
		}, nil
	}
}

// triggerWebhook triggers a Zapier webhook
func (z *ZapierIntegration) triggerWebhook(ctx context.Context, params map[string]interface{}) (*integrations.ActionResult, error) {
	webhookURL, _ := params["webhook_url"].(string)
	data, _ := params["data"]

	if webhookURL == "" {
		return &integrations.ActionResult{
			Success: false,
			Error:   "webhook_url is required",
		}, nil
	}

	var jsonData []byte
	var err error
	if dataStr, ok := data.(string); ok {
		jsonData = []byte(dataStr)
	} else {
		jsonData, err = json.Marshal(data)
		if err != nil {
			return &integrations.ActionResult{
				Success: false,
				Error:   fmt.Sprintf("failed to marshal data: %v", err),
			}, nil
		}
	}

	req, err := http.NewRequestWithContext(ctx, "POST", webhookURL, bytes.NewReader(jsonData))
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create request: %v", err),
		}, nil
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to execute request: %v", err),
		}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("Webhook returned status %d: %s", resp.StatusCode, string(bodyBytes)),
		}, nil
	}

	return &integrations.ActionResult{
		Success: true,
		Message: "Webhook triggered successfully",
	}, nil
}

// init registers the Zapier integration with the registry
func init() {
	integrations.RegisterIntegration("zapier", &ZapierIntegration{})
}
