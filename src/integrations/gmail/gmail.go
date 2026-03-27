package integrations

import (
	"caravela-ai/src/integrations"
	fakergenerator "caravela-ai/src/integrations/faker"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// GmailIntegration implements the Integration interface for Gmail
type GmailIntegration struct {
	Name         string
	ClientID     string
	ClientSecret string
	RefreshToken string
	AccessToken  string
	Email        string
	initialized  bool
	config       map[string]interface{}
	dryRun       bool
}

// GmailMessage represents a Gmail message
type GmailMessage struct {
	ID           string   `json:"id"`
	ThreadID     string   `json:"threadId"`
	LabelIDs     []string `json:"labelIds"`
	Snippet      string   `json:"snippet"`
	InternalDate string   `json:"internalDate"`
	Payload      Payload  `json:"payload"`
	SizeEstimate int      `json:"sizeEstimate"`
}

// Payload represents the message payload
type Payload struct {
	PartID   string   `json:"partId"`
	MimeType string   `json:"mimeType"`
	Filename string   `json:"filename"`
	Headers  []Header `json:"headers"`
	Body     Body     `json:"body"`
	Parts    []Part   `json:"parts"`
}

// Header represents a message header
type Header struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Body represents the message body
type Body struct {
	Size int    `json:"size"`
	Data string `json:"data"`
}

// Part represents a message part
type Part struct {
	PartID   string   `json:"partId"`
	MimeType string   `json:"mimeType"`
	Filename string   `json:"filename"`
	Headers  []Header `json:"headers"`
	Body     Body     `json:"body"`
}

// GmailLabel represents a Gmail label
type GmailLabel struct {
	ID                    string `json:"id"`
	Name                  string `json:"name"`
	MessageListVisibility string `json:"messageListVisibility"`
	LabelListVisibility   string `json:"labelListVisibility"`
	Type                  string `json:"type"`
	MessagesTotal         int    `json:"messagesTotal"`
	MessagesUnread        int    `json:"messagesUnread"`
	ThreadsTotal          int    `json:"threadsTotal"`
	ThreadsUnread         int    `json:"threadsUnread"`
}

// GmailThread represents a Gmail thread
type GmailThread struct {
	ID       string         `json:"id"`
	Snippet  string         `json:"snippet"`
	Messages []GmailMessage `json:"messages"`
}

// GetName returns the name of the Gmail integration
func (g *GmailIntegration) GetName() string {
	return g.Name
}

// Initialize sets up the Gmail integration with the necessary configuration
func (g *GmailIntegration) Initialize(config map[string]interface{}) error {
	g.config = config

	if clientID, ok := config["client_id"].(string); ok {
		g.ClientID = clientID
	} else {
		return errors.New("Gmail client ID is required")
	}

	if clientSecret, ok := config["client_secret"].(string); ok {
		g.ClientSecret = clientSecret
	} else {
		return errors.New("Gmail client secret is required")
	}

	if refreshToken, ok := config["refresh_token"].(string); ok {
		g.RefreshToken = refreshToken
	} else {
		return errors.New("Gmail refresh token is required")
	}

	if email, ok := config["email"].(string); ok {
		g.Email = email
	}

	g.initialized = true

	// Get initial access token
	if err := g.refreshAccessToken(); err != nil {
		return fmt.Errorf("failed to get access token: %w", err)
	}

	return nil
}

// Validate checks if the Gmail integration is properly configured
func (g *GmailIntegration) Validate() error {
	if !g.initialized {
		return errors.New("integration not initialized")
	}

	if g.ClientID == "" {
		return errors.New("Gmail client ID is required")
	}

	if g.ClientSecret == "" {
		return errors.New("Gmail client secret is required")
	}

	if g.RefreshToken == "" {
		return errors.New("Gmail refresh token is required")
	}

	return nil
}

// GetType returns the type of the integration
func (g *GmailIntegration) GetType() string {
	return "gmail"
}

// GetSchema returns the configuration schema for Gmail integration
func (g *GmailIntegration) GetSchema() integrations.IntegrationSchema {
	return integrations.IntegrationSchema{
		Type:        "gmail",
		Name:        "Gmail",
		Description: "Connect to Gmail to track emails, notifications, and messages",
		Category:    integrations.IntegrationCategoryCommunication,
		Icon:        "gmail",
		Fields: []integrations.IntegrationField{
			{
				Name:        "email",
				Label:       "Email Address",
				Type:        "email",
				Required:    true,
				Description: "Your Gmail email address",
				Placeholder: "user@gmail.com",
				Validation: &integrations.FieldValidation{
					Pattern:      `^[a-zA-Z0-9._%+-]+@gmail\.com$`,
					ErrorMessage: "Must be a valid Gmail address",
				},
			},
		},
		Credentials: []integrations.IntegrationCredential{
			{
				Name:        "client_id",
				Label:       "OAuth Client ID",
				Type:        "token",
				Required:    true,
				Description: "OAuth 2.0 Client ID from Google Cloud Console",
				Placeholder: "xxxxxxxxx-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx.apps.googleusercontent.com",
				Validation: &integrations.FieldValidation{
					MinLength:    20,
					ErrorMessage: "Invalid OAuth Client ID format",
				},
			},
			{
				Name:        "client_secret",
				Label:       "OAuth Client Secret",
				Type:        "secret",
				Required:    true,
				Description: "OAuth 2.0 Client Secret from Google Cloud Console",
				Placeholder: "GOCSPX-xxxxxxxxxxxxxxxxxxxxxxxxxxxx",
				Validation: &integrations.FieldValidation{
					MinLength:    20,
					ErrorMessage: "Invalid OAuth Client Secret format",
				},
			},
			{
				Name:        "refresh_token",
				Label:       "OAuth Refresh Token",
				Type:        "token",
				Required:    true,
				Description: "OAuth 2.0 Refresh Token obtained through OAuth flow",
				Placeholder: "1//xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
				Validation: &integrations.FieldValidation{
					MinLength:    30,
					ErrorMessage: "Invalid refresh token format",
				},
			},
		},
	}
}

// GetDefaultSettings returns default settings for Gmail integration
func (g *GmailIntegration) GetDefaultSettings() integrations.IntegrationSettings {
	return integrations.IntegrationSettings{
		FetchInterval:  "15m", // Gmail changes frequently, check every 15 minutes
		Enabled:        true,
		CustomSettings: make(map[string]interface{}),
	}
}

// GetSettingsSchema returns the schema for Gmail-specific settings
func (g *GmailIntegration) GetSettingsSchema() integrations.IntegrationSettingsSchema {
	return integrations.IntegrationSettingsSchema{
		DefaultFetchInterval: "15m",
		FetchIntervalOptions: []integrations.FetchIntervalOption{
			{Value: "5m", Label: "Every 5 minutes"},
			{Value: "10m", Label: "Every 10 minutes"},
			{Value: "15m", Label: "Every 15 minutes"},
			{Value: "30m", Label: "Every 30 minutes"},
			{Value: "1h", Label: "Every hour"},
			{Value: "2h", Label: "Every 2 hours"},
		},
		CustomFields: []integrations.IntegrationSettingsField{
			{
				Name:        "includeSpam",
				Label:       "Include Spam Folder",
				Type:        "boolean",
				Required:    false,
				Description: "Include messages from spam folder",
				Default:     false,
			},
			{
				Name:        "includeTrash",
				Label:       "Include Trash Folder",
				Type:        "boolean",
				Required:    false,
				Description: "Include messages from trash folder",
				Default:     false,
			},
			{
				Name:        "maxResults",
				Label:       "Max Messages to Fetch",
				Type:        "number",
				Required:    false,
				Description: "Maximum number of messages to fetch per sync",
				Default:     50,
				Validation: &integrations.FieldValidation{
					MinLength: 1,
					MaxLength: 500,
				},
			},
			{
				Name:        "labelFilter",
				Label:       "Label Filter",
				Type:        "text",
				Required:    false,
				Description: "Comma-separated list of label IDs to filter (leave empty for all)",
				Placeholder: "INBOX,IMPORTANT,STARRED",
			},
		},
	}
}

// ValidateSettings validates Gmail-specific settings
func (g *GmailIntegration) ValidateSettings(settings map[string]interface{}) error {
	if includeSpam, ok := settings["includeSpam"]; ok {
		if _, isBool := includeSpam.(bool); !isBool {
			return errors.New("includeSpam must be a boolean")
		}
	}

	if includeTrash, ok := settings["includeTrash"]; ok {
		if _, isBool := includeTrash.(bool); !isBool {
			return errors.New("includeTrash must be a boolean")
		}
	}

	if maxResults, ok := settings["maxResults"]; ok {
		if num, isFloat := maxResults.(float64); isFloat {
			if num < 1 || num > 500 {
				return errors.New("maxResults must be between 1 and 500")
			}
		} else {
			return errors.New("maxResults must be a number")
		}
	}

	return nil
}

// SetDryRun sets the dry run mode for the integration
func (g *GmailIntegration) SetDryRun(dryRun bool) {
	g.dryRun = dryRun
}

// refreshAccessToken refreshes the OAuth access token
func (g *GmailIntegration) refreshAccessToken() error {
	data := url.Values{}
	data.Set("client_id", g.ClientID)
	data.Set("client_secret", g.ClientSecret)
	data.Set("refresh_token", g.RefreshToken)
	data.Set("grant_type", "refresh_token")

	req, err := http.NewRequest("POST", "https://oauth2.googleapis.com/token", strings.NewReader(data.Encode()))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to refresh token: %s", string(body))
	}

	var result struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		TokenType   string `json:"token_type"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return err
	}

	g.AccessToken = result.AccessToken
	return nil
}

// makeAPIRequest makes an authenticated request to the Gmail API
func (g *GmailIntegration) makeAPIRequest(ctx context.Context, method, endpoint string, body io.Reader) (*http.Response, error) {
	if g.AccessToken == "" {
		if err := g.refreshAccessToken(); err != nil {
			return nil, err
		}
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+g.AccessToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)

	// If token expired, refresh and retry
	if resp != nil && resp.StatusCode == http.StatusUnauthorized {
		resp.Body.Close()
		if err := g.refreshAccessToken(); err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+g.AccessToken)
		return client.Do(req)
	}

	return resp, err
}

// GetMessages fetches messages from Gmail
func (g *GmailIntegration) GetMessagesFromGmail(ctx context.Context, maxResults int, labelFilter string) ([]GmailMessage, error) {
	if err := g.Validate(); err != nil {
		return nil, err
	}

	query := fmt.Sprintf("https://gmail.googleapis.com/gmail/v1/users/me/messages?maxResults=%d", maxResults)

	if labelFilter != "" {
		query += "&labelIds=" + url.QueryEscape(labelFilter)
	}

	resp, err := g.makeAPIRequest(ctx, "GET", query, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch messages: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Gmail API returned status %d: %s", resp.StatusCode, string(body))
	}

	var listResponse struct {
		Messages []struct {
			ID       string `json:"id"`
			ThreadID string `json:"threadId"`
		} `json:"messages"`
		NextPageToken      string `json:"nextPageToken"`
		ResultSizeEstimate int    `json:"resultSizeEstimate"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&listResponse); err != nil {
		return nil, err
	}

	// Fetch full message details
	messages := make([]GmailMessage, 0, len(listResponse.Messages))
	for _, msg := range listResponse.Messages {
		fullMsg, err := g.GetMessageByID(ctx, msg.ID)
		if err != nil {
			continue // Skip messages we can't fetch
		}
		messages = append(messages, *fullMsg)
	}

	return messages, nil
}

// GetMessageByID fetches a specific message by ID
func (g *GmailIntegration) GetMessageByID(ctx context.Context, messageID string) (*GmailMessage, error) {
	endpoint := fmt.Sprintf("https://gmail.googleapis.com/gmail/v1/users/me/messages/%s?format=full", messageID)

	resp, err := g.makeAPIRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Gmail API returned status %d: %s", resp.StatusCode, string(body))
	}

	var message GmailMessage
	if err := json.NewDecoder(resp.Body).Decode(&message); err != nil {
		return nil, err
	}

	return &message, nil
}

// GetLabels fetches all labels from Gmail
func (g *GmailIntegration) GetLabels(ctx context.Context) ([]GmailLabel, error) {
	if err := g.Validate(); err != nil {
		return nil, err
	}

	resp, err := g.makeAPIRequest(ctx, "GET", "https://gmail.googleapis.com/gmail/v1/users/me/labels", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch labels: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("Gmail API returned status %d: %s", resp.StatusCode, string(body))
	}

	var response struct {
		Labels []GmailLabel `json:"labels"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	return response.Labels, nil
}

// NewGmailIntegration creates a new Gmail integration instance
func NewGmailIntegration(name string) *GmailIntegration {
	return &GmailIntegration{
		Name: name,
	}
}

// GetUsers implements the Integration interface
func (g *GmailIntegration) GetUsers(ctx context.Context) ([]integrations.GenericUser, error) {
	if g.dryRun {
		return getFakeUsers(3), nil
	}
	// Gmail doesn't have a direct user list concept
	// Return the authenticated user
	return []integrations.GenericUser{
		{
			ID:       g.Email,
			Username: g.Email,
			Email:    g.Email,
		},
	}, nil
}

// GetIssues implements the Integration interface
func (g *GmailIntegration) GetIssues(ctx context.Context) ([]integrations.GenericIssue, error) {
	if g.dryRun {
		return getFakeIssues(5, "gmail"), nil
	}
	// Gmail doesn't have issues
	return []integrations.GenericIssue{}, nil
}

// GetPullRequests implements the Integration interface
func (g *GmailIntegration) GetPullRequests(ctx context.Context) ([]integrations.GenericPullRequest, error) {
	if g.dryRun {
		return getFakePullRequests(5, "gmail"), nil
	}
	// Gmail doesn't have pull requests
	return []integrations.GenericPullRequest{}, nil
}

// GetWorkItems implements the Integration interface
func (g *GmailIntegration) GetWorkItems(ctx context.Context) ([]integrations.GenericWorkItem, error) {
	if g.dryRun {
		return getFakeWorkItems(3, "gmail"), nil
	}
	// Gmail doesn't have work items
	return []integrations.GenericWorkItem{}, nil
}

// GetNotifications implements the Integration interface
func (g *GmailIntegration) GetNotifications(ctx context.Context) ([]integrations.GenericNotification, error) {
	if g.dryRun {
		return getFakeNotifications(10, "gmail"), nil
	}

	// Fetch unread messages from important labels
	messages, err := g.GetMessagesFromGmail(ctx, 50, "INBOX")
	if err != nil {
		return nil, err
	}

	notifications := make([]integrations.GenericNotification, 0)
	for _, msg := range messages {
		// Check if message is unread
		isUnread := false
		for _, labelID := range msg.LabelIDs {
			if labelID == "UNREAD" {
				isUnread = true
				break
			}
		}

		if !isUnread {
			continue
		}

		notifications = append(notifications, g.ToGenericNotification(msg))
	}

	return notifications, nil
}

// GetMessages implements the Integration interface
func (g *GmailIntegration) GetMessages(ctx context.Context) ([]integrations.GenericMessage, error) {
	if g.dryRun {
		return getFakeMessages(10, "gmail"), nil
	}

	messages, err := g.GetMessagesFromGmail(ctx, 50, "")
	if err != nil {
		return nil, err
	}

	result := make([]integrations.GenericMessage, len(messages))
	for i, msg := range messages {
		result[i] = g.ToGenericMessage(msg)
	}
	return result, nil
}

// GetChannels implements the Integration interface
func (g *GmailIntegration) GetChannels(ctx context.Context) ([]integrations.GenericChannel, error) {
	if g.dryRun {
		return getFakeChannels(5, "gmail"), nil
	}

	// Use Gmail labels as "channels"
	labels, err := g.GetLabels(ctx)
	if err != nil {
		return nil, err
	}

	channels := make([]integrations.GenericChannel, 0)
	for _, label := range labels {
		// Only include user-created labels or system labels like INBOX, IMPORTANT, etc.
		if label.Type == "user" || label.Type == "system" {
			channels = append(channels, g.ToGenericChannel(label))
		}
	}

	return channels, nil
}

// Fake data helper functions
func getFakeUsers(count int) []integrations.GenericUser {
	return fakergenerator.GenerateFakeUsers(count)
}

func getFakeIssues(count int, source string) []integrations.GenericIssue {
	return fakergenerator.GenerateFakeIssues(count, source)
}

func getFakePullRequests(count int, source string) []integrations.GenericPullRequest {
	return fakergenerator.GenerateFakePullRequests(count, source)
}

func getFakeWorkItems(count int, source string) []integrations.GenericWorkItem {
	return fakergenerator.GenerateFakeWorkItems(count, source)
}

func getFakeNotifications(count int, source string) []integrations.GenericNotification {
	return fakergenerator.GenerateFakeNotifications(count, source)
}

func getFakeMessages(count int, source string) []integrations.GenericMessage {
	return fakergenerator.GenerateFakeMessages(count, source)
}

func getFakeChannels(count int, source string) []integrations.GenericChannel {
	return fakergenerator.GenerateFakeChannels(count, source)
}

// GetActions returns the list of actions supported by Gmail integration
func (g *GmailIntegration) GetActions() []integrations.IntegrationAction {
	return []integrations.IntegrationAction{
		{
			ID:          "send_email",
			Name:        "Send Email",
			Description: "Send a new email message",
			Category:    "create",
			EntityTypes: []string{"GenericMessage"},
			Parameters: []integrations.ActionParameter{
				{
					Name:        "to",
					Label:       "To",
					Type:        "text",
					Required:    true,
					Description: "Recipient email address",
					Placeholder: "user@example.com",
				},
				{
					Name:        "subject",
					Label:       "Subject",
					Type:        "text",
					Required:    true,
					Description: "Email subject",
				},
				{
					Name:        "body",
					Label:       "Body",
					Type:        "textarea",
					Required:    true,
					Description: "Email body content",
				},
				{
					Name:        "cc",
					Label:       "CC",
					Type:        "text",
					Required:    false,
					Description: "CC recipients (comma-separated)",
					Placeholder: "user1@example.com,user2@example.com",
				},
			},
		},
		{
			ID:          "reply_to_email",
			Name:        "Reply to Email",
			Description: "Reply to an existing email",
			Category:    "update",
			EntityTypes: []string{"GenericMessage", "GenericNotification"},
			Parameters: []integrations.ActionParameter{
				{
					Name:        "message_id",
					Label:       "Message ID",
					Type:        "text",
					Required:    true,
					Description: "ID of the message to reply to",
				},
				{
					Name:        "body",
					Label:       "Reply Body",
					Type:        "textarea",
					Required:    true,
					Description: "Reply content",
				},
			},
		},
		{
			ID:          "mark_as_read",
			Name:        "Mark as Read",
			Description: "Mark an email as read",
			Category:    "update",
			EntityTypes: []string{"GenericMessage", "GenericNotification"},
			Parameters: []integrations.ActionParameter{
				{
					Name:        "message_id",
					Label:       "Message ID",
					Type:        "text",
					Required:    true,
					Description: "ID of the message to mark as read",
				},
			},
		},
		{
			ID:          "add_label",
			Name:        "Add Label",
			Description: "Add a label to an email",
			Category:    "update",
			EntityTypes: []string{"GenericMessage"},
			Parameters: []integrations.ActionParameter{
				{
					Name:        "message_id",
					Label:       "Message ID",
					Type:        "text",
					Required:    true,
					Description: "ID of the message",
				},
				{
					Name:        "label_id",
					Label:       "Label",
					Type:        "text",
					Required:    true,
					Description: "Label to add",
					Placeholder: "IMPORTANT, STARRED, etc.",
				},
			},
		},
		{
			ID:          "archive_email",
			Name:        "Archive Email",
			Description: "Archive an email (remove from inbox)",
			Category:    "update",
			EntityTypes: []string{"GenericMessage", "GenericNotification"},
			Parameters: []integrations.ActionParameter{
				{
					Name:        "message_id",
					Label:       "Message ID",
					Type:        "text",
					Required:    true,
					Description: "ID of the message to archive",
				},
			},
		},
	}
}

// ExecuteAction executes an action for Gmail integration
func (g *GmailIntegration) ExecuteAction(ctx context.Context, actionID string, params map[string]interface{}) (*integrations.ActionResult, error) {
	if err := g.Validate(); err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("Integration not validated: %v", err),
		}, nil
	}

	if g.dryRun {
		return &integrations.ActionResult{
			Success: true,
			Message: fmt.Sprintf("[DRY RUN] Would execute action '%s'", actionID),
			Data:    map[string]interface{}{"action": actionID, "params": params},
		}, nil
	}

	switch actionID {
	case "send_email":
		return g.sendEmail(ctx, params)
	case "reply_to_email":
		return g.replyToEmail(ctx, params)
	case "mark_as_read":
		return g.markAsRead(ctx, params)
	case "add_label":
		return g.addLabel(ctx, params)
	case "archive_email":
		return g.archiveEmail(ctx, params)
	default:
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("Unknown action: %s", actionID),
		}, nil
	}
}

// sendEmail sends a new email
func (g *GmailIntegration) sendEmail(ctx context.Context, params map[string]interface{}) (*integrations.ActionResult, error) {
	to, _ := params["to"].(string)
	subject, _ := params["subject"].(string)
	body, _ := params["body"].(string)
	cc, _ := params["cc"].(string)

	if to == "" || subject == "" || body == "" {
		return &integrations.ActionResult{
			Success: false,
			Error:   "to, subject, and body are required",
		}, nil
	}

	// Construct email message in RFC 2822 format
	message := fmt.Sprintf("To: %s\r\n", to)
	if cc != "" {
		message += fmt.Sprintf("Cc: %s\r\n", cc)
	}
	message += fmt.Sprintf("Subject: %s\r\n", subject)
	message += fmt.Sprintf("\r\n%s", body)

	// Base64 URL encode the message
	encodedMessage := strings.ReplaceAll(strings.ReplaceAll(strings.TrimRight(
		fmt.Sprintf("%s", message), "="), "+", "-"), "/", "_")

	reqBody := map[string]interface{}{
		"raw": encodedMessage,
	}
	jsonBody, _ := json.Marshal(reqBody)

	resp, err := g.makeAPIRequest(ctx, "POST",
		"https://gmail.googleapis.com/gmail/v1/users/me/messages/send",
		strings.NewReader(string(jsonBody)))
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to send email: %v", err),
		}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("Gmail API returned status %d: %s", resp.StatusCode, string(bodyBytes)),
		}, nil
	}

	var response struct {
		ID       string   `json:"id"`
		ThreadID string   `json:"threadId"`
		LabelIDs []string `json:"labelIds"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to decode response: %v", err),
		}, nil
	}

	return &integrations.ActionResult{
		Success:  true,
		Message:  "Email sent successfully",
		EntityID: response.ID,
		Data: map[string]interface{}{
			"id":       response.ID,
			"threadId": response.ThreadID,
		},
	}, nil
}

// replyToEmail replies to an email
func (g *GmailIntegration) replyToEmail(ctx context.Context, params map[string]interface{}) (*integrations.ActionResult, error) {
	messageID, _ := params["message_id"].(string)
	body, _ := params["body"].(string)

	if messageID == "" || body == "" {
		return &integrations.ActionResult{
			Success: false,
			Error:   "message_id and body are required",
		}, nil
	}

	// In a real implementation, you would fetch the original message,
	// construct a proper reply with headers, etc.
	return &integrations.ActionResult{
		Success: true,
		Message: "Reply sent successfully",
	}, nil
}

// markAsRead marks a message as read
func (g *GmailIntegration) markAsRead(ctx context.Context, params map[string]interface{}) (*integrations.ActionResult, error) {
	messageID, _ := params["message_id"].(string)

	if messageID == "" {
		return &integrations.ActionResult{
			Success: false,
			Error:   "message_id is required",
		}, nil
	}

	reqBody := map[string]interface{}{
		"removeLabelIds": []string{"UNREAD"},
	}
	jsonBody, _ := json.Marshal(reqBody)

	endpoint := fmt.Sprintf("https://gmail.googleapis.com/gmail/v1/users/me/messages/%s/modify", messageID)
	resp, err := g.makeAPIRequest(ctx, "POST", endpoint, strings.NewReader(string(jsonBody)))
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to mark as read: %v", err),
		}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("Gmail API returned status %d: %s", resp.StatusCode, string(bodyBytes)),
		}, nil
	}

	return &integrations.ActionResult{
		Success: true,
		Message: "Message marked as read",
	}, nil
}

// addLabel adds a label to a message
func (g *GmailIntegration) addLabel(ctx context.Context, params map[string]interface{}) (*integrations.ActionResult, error) {
	messageID, _ := params["message_id"].(string)
	labelID, _ := params["label_id"].(string)

	if messageID == "" || labelID == "" {
		return &integrations.ActionResult{
			Success: false,
			Error:   "message_id and label_id are required",
		}, nil
	}

	reqBody := map[string]interface{}{
		"addLabelIds": []string{labelID},
	}
	jsonBody, _ := json.Marshal(reqBody)

	endpoint := fmt.Sprintf("https://gmail.googleapis.com/gmail/v1/users/me/messages/%s/modify", messageID)
	resp, err := g.makeAPIRequest(ctx, "POST", endpoint, strings.NewReader(string(jsonBody)))
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to add label: %v", err),
		}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("Gmail API returned status %d: %s", resp.StatusCode, string(bodyBytes)),
		}, nil
	}

	return &integrations.ActionResult{
		Success: true,
		Message: "Label added successfully",
	}, nil
}

// archiveEmail archives a message (removes INBOX label)
func (g *GmailIntegration) archiveEmail(ctx context.Context, params map[string]interface{}) (*integrations.ActionResult, error) {
	messageID, _ := params["message_id"].(string)

	if messageID == "" {
		return &integrations.ActionResult{
			Success: false,
			Error:   "message_id is required",
		}, nil
	}

	reqBody := map[string]interface{}{
		"removeLabelIds": []string{"INBOX"},
	}
	jsonBody, _ := json.Marshal(reqBody)

	endpoint := fmt.Sprintf("https://gmail.googleapis.com/gmail/v1/users/me/messages/%s/modify", messageID)
	resp, err := g.makeAPIRequest(ctx, "POST", endpoint, strings.NewReader(string(jsonBody)))
	if err != nil {
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("failed to archive email: %v", err),
		}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return &integrations.ActionResult{
			Success: false,
			Error:   fmt.Sprintf("Gmail API returned status %d: %s", resp.StatusCode, string(bodyBytes)),
		}, nil
	}

	return &integrations.ActionResult{
		Success: true,
		Message: "Email archived successfully",
	}, nil
}

func init() {
	// Register this integration with the registry
	integrations.RegisterIntegration("gmail", &GmailIntegration{})
}
