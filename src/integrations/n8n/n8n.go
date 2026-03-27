package n8n

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"caravela-ai/src/integrations"
)

// N8nIntegration implements the Integration interface for n8n (self-hosted or cloud).
type N8nIntegration struct {
	Name        string
	BaseURL     string
	APIKey      string
	client      *http.Client
	initialized bool
	dryRun      bool
}

type n8nWorkflowRow struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type n8nExecutionRow struct {
	ID         string `json:"id"`
	Status     string `json:"status"`
	WorkflowID string `json:"workflowId"`
	Mode       string `json:"mode"`
	StartedAt  string `json:"startedAt"`
	StoppedAt  string `json:"stoppedAt"`
	Finished   bool   `json:"finished"`
}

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

// GetName returns the integration display name.
func (n *N8nIntegration) GetName() string {
	if n.Name != "" {
		return n.Name
	}
	return "n8n"
}

// Initialize configures the n8n integration (base URL and API key).
func (n *N8nIntegration) Initialize(config map[string]interface{}) error {
	if apiKey, ok := config["api_key"].(string); ok && apiKey != "" {
		n.APIKey = apiKey
	} else {
		return errors.New("n8n API key is required")
	}

	if baseURL, ok := config["base_url"].(string); ok && baseURL != "" {
		n.BaseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	} else {
		return errors.New("n8n base URL is required")
	}

	if name, ok := config["name"].(string); ok {
		n.Name = name
	}

	n.client = createHTTPClient()
	n.initialized = true
	return nil
}

// Validate checks required configuration.
func (n *N8nIntegration) Validate() error {
	if !n.initialized {
		return errors.New("integration not initialized")
	}
	if n.APIKey == "" {
		return errors.New("n8n API key is required")
	}
	if n.BaseURL == "" {
		return errors.New("n8n base URL is required")
	}
	return nil
}

// GetType returns the integration type id.
func (n *N8nIntegration) GetType() string {
	return "n8n"
}

// SetDryRun toggles dry-run mode for actions.
func (n *N8nIntegration) SetDryRun(dryRun bool) {
	n.dryRun = dryRun
}

func (n *N8nIntegration) doRequest(ctx context.Context, method, pathWithQuery string, body io.Reader) ([]byte, error) {
	url := n.BaseURL + "/api/v1" + pathWithQuery
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-N8N-API-KEY", n.APIKey)

	resp, err := n.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(respBody))
	}
	return respBody, nil
}

func (n *N8nIntegration) listWorkflowNames(ctx context.Context) (map[string]string, error) {
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	body, err := n.doRequest(ctxWithTimeout, "GET", "/workflows?limit=250", nil)
	if err != nil {
		return nil, err
	}

	var wrapped struct {
		Data []n8nWorkflowRow `json:"data"`
	}
	if err := json.Unmarshal(body, &wrapped); err != nil {
		return nil, fmt.Errorf("parse workflows: %w", err)
	}
	out := make(map[string]string, len(wrapped.Data))
	for _, w := range wrapped.Data {
		if w.ID != "" {
			out[w.ID] = w.Name
		}
	}
	return out, nil
}

func (n *N8nIntegration) listExecutions(ctx context.Context, limit int) ([]n8nExecutionRow, error) {
	if limit <= 0 || limit > 250 {
		limit = 50
	}
	ctxWithTimeout, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()

	path := fmt.Sprintf("/executions?limit=%d", limit)
	body, err := n.doRequest(ctxWithTimeout, "GET", path, nil)
	if err != nil {
		return nil, err
	}

	var wrapped struct {
		Data []n8nExecutionRow `json:"data"`
	}
	if err := json.Unmarshal(body, &wrapped); err != nil {
		return nil, fmt.Errorf("parse executions: %w", err)
	}
	return wrapped.Data, nil
}

// GetSchema returns the configuration schema for the UI.
func (n *N8nIntegration) GetSchema() integrations.IntegrationSchema {
	return integrations.IntegrationSchema{
		Type:        "n8n",
		Name:        "n8n",
		Description: "Connect to n8n to monitor workflow executions and trigger webhooks",
		Category:    integrations.IntegrationCategoryAutomation,
		Fields: []integrations.IntegrationField{
			{
				Name:        "base_url",
				Label:       "Instance URL",
				Type:        "url",
				Required:    true,
				Description: "Your n8n base URL (no trailing path), e.g. https://your-name.app.n8n.cloud or https://n8n.example.com",
				Placeholder: "https://",
			},
		},
		Credentials: []integrations.IntegrationCredential{
			{
				Name:        "api_key",
				Label:       "API key",
				Type:        "password",
				Required:    true,
				Description: "Create under Settings → n8n API (header X-N8N-API-KEY)",
			},
		},
		Actions: n.GetActions(),
	}
}

// GetUsers implements Integration.
func (n *N8nIntegration) GetUsers(ctx context.Context) ([]integrations.GenericUser, error) {
	return []integrations.GenericUser{}, nil
}

// GetIssues implements Integration.
func (n *N8nIntegration) GetIssues(ctx context.Context) ([]integrations.GenericIssue, error) {
	return []integrations.GenericIssue{}, nil
}

// GetPullRequests implements Integration.
func (n *N8nIntegration) GetPullRequests(ctx context.Context) ([]integrations.GenericPullRequest, error) {
	return []integrations.GenericPullRequest{}, nil
}

// GetWorkItems maps recent workflow executions to generic work items.
func (n *N8nIntegration) GetWorkItems(ctx context.Context) ([]integrations.GenericWorkItem, error) {
	if err := n.Validate(); err != nil {
		return nil, err
	}

	names, err := n.listWorkflowNames(ctx)
	if err != nil {
		return nil, err
	}

	execs, err := n.listExecutions(ctx, 50)
	if err != nil {
		return nil, err
	}

	out := make([]integrations.GenericWorkItem, 0, len(execs))
	for _, ex := range execs {
		wfName := workflowDisplayName(names, ex.WorkflowID)
		out = append(out, ToGenericWorkItem(ex, wfName))
	}
	return out, nil
}

// GetNotifications surfaces failed executions as notifications.
func (n *N8nIntegration) GetNotifications(ctx context.Context) ([]integrations.GenericNotification, error) {
	if err := n.Validate(); err != nil {
		return nil, err
	}

	names, err := n.listWorkflowNames(ctx)
	if err != nil {
		return nil, err
	}

	execs, err := n.listExecutions(ctx, 50)
	if err != nil {
		return nil, err
	}

	var out []integrations.GenericNotification
	for _, ex := range execs {
		if ex.Status != "error" {
			continue
		}
		wfName := workflowDisplayName(names, ex.WorkflowID)
		out = append(out, ToGenericNotificationError(ex, wfName))
	}
	return out, nil
}

// GetMessages implements Integration.
func (n *N8nIntegration) GetMessages(ctx context.Context) ([]integrations.GenericMessage, error) {
	return []integrations.GenericMessage{}, nil
}

// GetChannels implements Integration.
func (n *N8nIntegration) GetChannels(ctx context.Context) ([]integrations.GenericChannel, error) {
	return []integrations.GenericChannel{}, nil
}

// GetDefaultSettings returns default scheduler settings.
func (n *N8nIntegration) GetDefaultSettings() integrations.IntegrationSettings {
	return integrations.IntegrationSettings{
		FetchInterval:  "1h",
		Enabled:        true,
		CustomSettings: make(map[string]interface{}),
	}
}

// GetSettingsSchema returns configurable settings.
func (n *N8nIntegration) GetSettingsSchema() integrations.IntegrationSettingsSchema {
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
		CustomFields: []integrations.IntegrationSettingsField{},
	}
}

// ValidateSettings validates custom settings.
func (n *N8nIntegration) ValidateSettings(map[string]interface{}) error {
	return nil
}

// GetActions returns supported actions.
func (n *N8nIntegration) GetActions() []integrations.IntegrationAction {
	return []integrations.IntegrationAction{
		{
			ID:          "trigger_webhook",
			Name:        "Trigger webhook",
			Description: "POST JSON to an n8n webhook URL (production or test URL from the Webhook node)",
			Category:    "custom",
			EntityTypes: []string{"GenericMessage", "GenericNotification", "GenericWorkItem"},
			Parameters: []integrations.ActionParameter{
				{
					Name:        "webhook_url",
					Label:       "Webhook URL",
					Type:        "url",
					Required:    true,
					Description: "Full webhook URL from your n8n workflow",
					Placeholder: "https://…/webhook/…",
				},
				{
					Name:        "data",
					Label:       "JSON payload",
					Type:        "json",
					Required:    true,
					Description: "JSON body sent to the webhook",
				},
			},
		},
	}
}

// ExecuteAction runs a supported action.
func (n *N8nIntegration) ExecuteAction(ctx context.Context, actionID string, params map[string]interface{}) (*integrations.ActionResult, error) {
	if err := n.Validate(); err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("integration not validated: %v", err),
		}, nil
	}

	if n.dryRun {
		return &integrations.ActionResult{
			Success: true,
			Message: fmt.Sprintf("[DRY RUN] Would execute action '%s'", actionID),
			Data:    map[string]interface{}{"action": actionID, "params": params},
		}, nil
	}

	switch actionID {
	case "trigger_webhook":
		return n.triggerWebhook(ctx, params)
	default:
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("unknown action: %s", actionID),
		}, nil
	}
}

func (n *N8nIntegration) triggerWebhook(ctx context.Context, params map[string]interface{}) (*integrations.ActionResult, error) {
	webhookURL, _ := params["webhook_url"].(string)
	data := params["data"]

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

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhookURL, bytes.NewReader(jsonData))
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to create request: %v", err),
		}, nil
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 60 * time.Second}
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
			Error:   fmt.Sprintf("webhook returned status %d: %s", resp.StatusCode, string(bodyBytes)),
		}, nil
	}

	return &integrations.ActionResult{
		Success: true,
		Message: "Webhook triggered successfully",
	}, nil
}

func init() {
	integrations.RegisterIntegration("n8n", &N8nIntegration{})
}
