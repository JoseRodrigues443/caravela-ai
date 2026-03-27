package integrations

import (
	"caravela-ai/src/integrations"
	"context"
	"testing"
)

func TestGmailIntegration_GetName(t *testing.T) {
	integration := NewGmailIntegration("test-gmail")

	if integration.GetName() != "test-gmail" {
		t.Errorf("Expected name 'test-gmail', got '%s'", integration.GetName())
	}
}

func TestGmailIntegration_GetType(t *testing.T) {
	integration := NewGmailIntegration("test-gmail")

	if integration.GetType() != "gmail" {
		t.Errorf("Expected type 'gmail', got '%s'", integration.GetType())
	}
}

func TestGmailIntegration_Initialize(t *testing.T) {
	integration := NewGmailIntegration("test-gmail")

	tests := []struct {
		name        string
		config      map[string]interface{}
		expectError bool
	}{
		{
			name: "valid configuration",
			config: map[string]interface{}{
				"client_id":     "test-client-id.apps.googleusercontent.com",
				"client_secret": "GOCSPX-test-client-secret",
				"refresh_token": "1//test-refresh-token-xxxxxxxxxxxxxxxxxxxxxxxxx",
				"email":         "test@gmail.com",
			},
			expectError: true, // Will error due to invalid credentials, but that's expected in tests
		},
		{
			name: "missing client_id",
			config: map[string]interface{}{
				"client_secret": "GOCSPX-test-client-secret",
				"refresh_token": "1//test-refresh-token",
				"email":         "test@gmail.com",
			},
			expectError: true,
		},
		{
			name: "missing client_secret",
			config: map[string]interface{}{
				"client_id":     "test-client-id.apps.googleusercontent.com",
				"refresh_token": "1//test-refresh-token",
				"email":         "test@gmail.com",
			},
			expectError: true,
		},
		{
			name: "missing refresh_token",
			config: map[string]interface{}{
				"client_id":     "test-client-id.apps.googleusercontent.com",
				"client_secret": "GOCSPX-test-client-secret",
				"email":         "test@gmail.com",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := integration.Initialize(tt.config)
			if (err != nil) != tt.expectError {
				t.Errorf("Initialize() error = %v, expectError %v", err, tt.expectError)
			}
		})
	}
}

func TestGmailIntegration_Validate(t *testing.T) {
	integration := NewGmailIntegration("test-gmail")

	// Should fail when not initialized
	if err := integration.Validate(); err == nil {
		t.Error("Expected validation to fail for uninitialized integration")
	}

	// Initialize with valid config (will fail to get token, but that's ok for validation test)
	config := map[string]interface{}{
		"client_id":     "test-client-id.apps.googleusercontent.com",
		"client_secret": "GOCSPX-test-client-secret",
		"refresh_token": "1//test-refresh-token-xxxxxxxxxxxxxxxxxxxxxxxxx",
		"email":         "test@gmail.com",
	}
	integration.Initialize(config)

	// Should pass validation now (config is set, even if token fetch fails)
	if integration.ClientID == "" || integration.ClientSecret == "" || integration.RefreshToken == "" {
		t.Error("Expected integration to be initialized after Initialize()")
	}
}

func TestGmailIntegration_GetSchema(t *testing.T) {
	integration := NewGmailIntegration("test-gmail")
	schema := integration.GetSchema()

	if schema.Type != "gmail" {
		t.Errorf("Expected schema type 'gmail', got '%s'", schema.Type)
	}

	if schema.Name != "Gmail" {
		t.Errorf("Expected schema name 'Gmail', got '%s'", schema.Name)
	}

	if schema.Category != integrations.IntegrationCategoryCommunication {
		t.Errorf("Expected schema category %q, got %q", integrations.IntegrationCategoryCommunication, schema.Category)
	}

	if len(schema.Fields) == 0 {
		t.Error("Expected schema to have fields")
	}

	if len(schema.Credentials) == 0 {
		t.Error("Expected schema to have credentials")
	}
}

func TestGmailIntegration_GetDefaultSettings(t *testing.T) {
	integration := NewGmailIntegration("test-gmail")
	settings := integration.GetDefaultSettings()

	if settings.FetchInterval != "15m" {
		t.Errorf("Expected fetch interval '15m', got '%s'", settings.FetchInterval)
	}

	if !settings.Enabled {
		t.Error("Expected default settings to be enabled")
	}
}

func TestGmailIntegration_GetSettingsSchema(t *testing.T) {
	integration := NewGmailIntegration("test-gmail")
	schema := integration.GetSettingsSchema()

	if schema.DefaultFetchInterval != "15m" {
		t.Errorf("Expected default fetch interval '15m', got '%s'", schema.DefaultFetchInterval)
	}

	if len(schema.FetchIntervalOptions) == 0 {
		t.Error("Expected fetch interval options to be defined")
	}

	if len(schema.CustomFields) == 0 {
		t.Error("Expected custom fields to be defined")
	}
}

func TestGmailIntegration_ValidateSettings(t *testing.T) {
	integration := NewGmailIntegration("test-gmail")

	tests := []struct {
		name        string
		settings    map[string]interface{}
		expectError bool
	}{
		{
			name: "valid settings",
			settings: map[string]interface{}{
				"includeSpam":  true,
				"includeTrash": false,
				"maxResults":   float64(100),
			},
			expectError: false,
		},
		{
			name: "invalid includeSpam type",
			settings: map[string]interface{}{
				"includeSpam": "true", // should be bool
			},
			expectError: true,
		},
		{
			name: "invalid maxResults range",
			settings: map[string]interface{}{
				"maxResults": float64(1000), // max is 500
			},
			expectError: true,
		},
		{
			name: "invalid maxResults type",
			settings: map[string]interface{}{
				"maxResults": "100", // should be number
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := integration.ValidateSettings(tt.settings)
			if (err != nil) != tt.expectError {
				t.Errorf("ValidateSettings() error = %v, expectError %v", err, tt.expectError)
			}
		})
	}
}

func TestGmailIntegration_DryRun(t *testing.T) {
	integration := NewGmailIntegration("test-gmail")
	integration.SetDryRun(true)

	ctx := context.Background()

	// Test dry run mode for various methods
	users, err := integration.GetUsers(ctx)
	if err != nil {
		t.Errorf("GetUsers() in dry run mode returned error: %v", err)
	}
	if len(users) == 0 {
		t.Error("Expected GetUsers() to return fake users in dry run mode")
	}

	notifications, err := integration.GetNotifications(ctx)
	if err != nil {
		t.Errorf("GetNotifications() in dry run mode returned error: %v", err)
	}
	if len(notifications) == 0 {
		t.Error("Expected GetNotifications() to return fake data in dry run mode")
	}

	messages, err := integration.GetMessages(ctx)
	if err != nil {
		t.Errorf("GetMessages() in dry run mode returned error: %v", err)
	}
	if len(messages) == 0 {
		t.Error("Expected GetMessages() to return fake data in dry run mode")
	}

	channels, err := integration.GetChannels(ctx)
	if err != nil {
		t.Errorf("GetChannels() in dry run mode returned error: %v", err)
	}
	if len(channels) == 0 {
		t.Error("Expected GetChannels() to return fake data in dry run mode")
	}
}

func TestGmailIntegration_GetActions(t *testing.T) {
	integration := NewGmailIntegration("test-gmail")
	actions := integration.GetActions()

	if len(actions) == 0 {
		t.Error("Expected integration to support actions")
	}

	// Check for expected actions
	expectedActions := map[string]bool{
		"send_email":     false,
		"reply_to_email": false,
		"mark_as_read":   false,
		"add_label":      false,
		"archive_email":  false,
	}

	for _, action := range actions {
		if _, exists := expectedActions[action.ID]; exists {
			expectedActions[action.ID] = true
		}
	}

	for actionID, found := range expectedActions {
		if !found {
			t.Errorf("Expected action '%s' not found", actionID)
		}
	}
}

func TestGmailIntegration_ExecuteAction_DryRun(t *testing.T) {
	integration := NewGmailIntegration("test-gmail")
	integration.SetDryRun(true)

	// Initialize to pass validation
	config := map[string]interface{}{
		"client_id":     "test-client-id.apps.googleusercontent.com",
		"client_secret": "GOCSPX-test-client-secret",
		"refresh_token": "1//test-refresh-token-xxxxxxxxxxxxxxxxxxxxxxxxx",
		"email":         "test@gmail.com",
	}
	integration.Initialize(config)

	ctx := context.Background()

	tests := []struct {
		name     string
		actionID string
		params   map[string]interface{}
	}{
		{
			name:     "send_email",
			actionID: "send_email",
			params: map[string]interface{}{
				"to":      "recipient@gmail.com",
				"subject": "Test Subject",
				"body":    "Test Body",
			},
		},
		{
			name:     "mark_as_read",
			actionID: "mark_as_read",
			params: map[string]interface{}{
				"message_id": "test-message-id",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := integration.ExecuteAction(ctx, tt.actionID, tt.params)
			if err != nil {
				t.Errorf("ExecuteAction() in dry run mode returned error: %v", err)
			}
			if !result.Success {
				t.Errorf("ExecuteAction() in dry run mode failed: %s", result.Error)
			}
		})
	}
}

func TestGmailIntegration_Mapper(t *testing.T) {
	integration := NewGmailIntegration("test-gmail")

	// Test ToGenericUser
	user := integration.ToGenericUser("test@gmail.com")
	if user.Email != "test@gmail.com" {
		t.Errorf("Expected email 'test@gmail.com', got '%s'", user.Email)
	}

	// Test ToGenericMessage
	msg := GmailMessage{
		ID:       "msg-123",
		ThreadID: "thread-456",
		Snippet:  "Test message snippet",
		LabelIDs: []string{"INBOX", "UNREAD"},
		Payload: Payload{
			Headers: []Header{
				{Name: "From", Value: "sender@gmail.com"},
				{Name: "Subject", Value: "Test Subject"},
			},
		},
		InternalDate: "1234567890000",
	}

	genericMsg := integration.ToGenericMessage(msg)
	if genericMsg.ID != "msg-123" {
		t.Errorf("Expected message ID 'msg-123', got '%s'", genericMsg.ID)
	}
	if genericMsg.ThreadID != "thread-456" {
		t.Errorf("Expected thread ID 'thread-456', got '%s'", genericMsg.ThreadID)
	}

	// Test ToGenericNotification
	notif := integration.ToGenericNotification(msg)
	if notif.ID != "msg-123" {
		t.Errorf("Expected notification ID 'msg-123', got '%s'", notif.ID)
	}
	if notif.Source != "gmail" {
		t.Errorf("Expected source 'gmail', got '%s'", notif.Source)
	}
	if notif.IsRead {
		t.Error("Expected message with UNREAD label to be unread")
	}

	// Test ToGenericChannel
	label := GmailLabel{
		ID:             "label-123",
		Name:           "Important",
		Type:           "system",
		MessagesTotal:  100,
		MessagesUnread: 5,
	}

	channel := integration.ToGenericChannel(label)
	if channel.ID != "label-123" {
		t.Errorf("Expected channel ID 'label-123', got '%s'", channel.ID)
	}
	if channel.Name != "Important" {
		t.Errorf("Expected channel name 'Important', got '%s'", channel.Name)
	}
	if channel.Source != "gmail" {
		t.Errorf("Expected source 'gmail', got '%s'", channel.Source)
	}
}

func TestGmailIntegration_RegistryInitialization(t *testing.T) {
	// Test that the integration is registered
	integType := integrations.GetIntegrationByName("gmail")
	if integType == nil {
		t.Error("Expected Gmail integration to be registered")
	}
}
