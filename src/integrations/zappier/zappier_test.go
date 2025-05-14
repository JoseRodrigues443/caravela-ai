package integrations

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockZapierServer creates a test server that mimics Zapier's API responses
func mockZapierServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check authentication
		if r.Header.Get("Authorization") != "Bearer test-api-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		switch r.URL.Path {
		case "/zaps":
			zaps := []ZapierZap{
				{
					ID:          "123",
					Title:       "Test Zap",
					Description: "Test Description",
					Status:      "on",
					CreatedAt:   time.Now(),
					UpdatedAt:   time.Now(),
					AppIDs:      []string{"app1", "app2"},
					IsShared:    false,
					OwnerID:     "owner1",
				},
			}
			if err := json.NewEncoder(w).Encode(zaps); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

		case "/zaps/123":
			zap := ZapierZap{
				ID:          "123",
				Title:       "Test Zap",
				Description: "Test Description",
				Status:      "on",
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
				AppIDs:      []string{"app1", "app2"},
				IsShared:    false,
				OwnerID:     "owner1",
			}
			if err := json.NewEncoder(w).Encode(zap); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

		case "/metrics/tasks":
			metrics := map[string]int{
				"total":   100,
				"success": 90,
				"error":   10,
				"pending": 0,
			}
			if err := json.NewEncoder(w).Encode(metrics); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

		case "/account":
			account := ZapierAccount{
				ID:             "acc1",
				Email:          "test@example.com",
				Name:           "Test User",
				CreatedAt:      time.Now(),
				Plan:           "professional",
				ZapCount:       10,
				ConnectedApps:  5,
				TasksThisMonth: 1000,
				TaskLimit:      10000,
			}
			if err := json.NewEncoder(w).Encode(account); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}

		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func TestZapierIntegration_Initialize(t *testing.T) {
	tests := []struct {
		name    string
		config  map[string]interface{}
		wantErr bool
	}{
		{
			name: "valid configuration",
			config: map[string]interface{}{
				"api_key":      "test-key",
				"base_url":     "https://api.test.com",
				"workspace_id": "ws1",
			},
			wantErr: false,
		},
		{
			name: "missing api key",
			config: map[string]interface{}{
				"base_url":     "https://api.test.com",
				"workspace_id": "ws1",
			},
			wantErr: true,
		},
		{
			name: "only api key",
			config: map[string]interface{}{
				"api_key": "test-key",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			z := NewZapierIntegration("test")
			if err := z.Initialize(tt.config); err != nil {
				t.Fatalf("Failed to initialize Zapier integration: %v", err)
			}
			assert.True(t, z.initialized)
		})
	}
}

func TestZapierIntegration_GetZaps(t *testing.T) {
	server := mockZapierServer()
	defer server.Close()

	z := NewZapierIntegration("test")
	if err := z.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": server.URL,
	}); err != nil {
		t.Fatalf("Failed to initialize Zapier integration: %v", err)
	}

	ctx := context.Background()
	zaps, err := z.GetZaps(ctx)
	require.NoError(t, err)
	assert.Len(t, zaps, 1)
	assert.Equal(t, "123", zaps[0].ID)
	assert.Equal(t, "Test Zap", zaps[0].Title)
}

func TestZapierIntegration_GetZapDetails(t *testing.T) {
	server := mockZapierServer()
	defer server.Close()

	z := NewZapierIntegration("test")
	if err := z.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": server.URL,
	}); err != nil {
		t.Fatalf("Failed to initialize Zapier integration: %v", err)
	}

	ctx := context.Background()
	zap, err := z.GetZapDetails(ctx, "123")
	require.NoError(t, err)
	assert.Equal(t, "123", zap.ID)
	assert.Equal(t, "Test Zap", zap.Title)
}

func TestZapierIntegration_GetTasksMetrics(t *testing.T) {
	server := mockZapierServer()
	defer server.Close()

	z := NewZapierIntegration("test")
	if err := z.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": server.URL,
	}); err != nil {
		t.Fatalf("Failed to initialize Zapier integration: %v", err)
	}

	ctx := context.Background()
	metrics, err := z.GetTasksMetrics(ctx, "month")
	require.NoError(t, err)
	assert.Equal(t, 100, metrics["total"])
	assert.Equal(t, 90, metrics["success"])
	assert.Equal(t, 10, metrics["error"])
}

func TestZapierIntegration_GetAccountInfo(t *testing.T) {
	server := mockZapierServer()
	defer server.Close()

	z := NewZapierIntegration("test")
	if err := z.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": server.URL,
	}); err != nil {
		t.Fatalf("Failed to initialize Zapier integration: %v", err)
	}

	ctx := context.Background()
	account, err := z.GetAccountInfo(ctx)
	require.NoError(t, err)
	assert.Equal(t, "acc1", account.ID)
	assert.Equal(t, "test@example.com", account.Email)
	assert.Equal(t, "professional", account.Plan)
}

func TestZapierIntegration_Validate(t *testing.T) {
	tests := []struct {
		name      string
		apiKey    string
		baseURL   string
		wantError bool
	}{
		{
			name:      "valid configuration",
			apiKey:    "test-key",
			baseURL:   "https://api.test.com",
			wantError: false,
		},
		{
			name:      "missing api key",
			baseURL:   "https://api.test.com",
			wantError: true,
		},
		{
			name:      "missing base url",
			apiKey:    "test-key",
			wantError: false, // Should use default base URL
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			z := NewZapierIntegration("test")
			config := map[string]interface{}{}
			if tt.apiKey != "" {
				config["api_key"] = tt.apiKey
			}
			if tt.baseURL != "" {
				config["base_url"] = tt.baseURL
			}

			if err := z.Initialize(config); err != nil {
				t.Fatalf("Failed to initialize Zapier integration: %v", err)
			}
			err := z.Validate()
			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestZapierIntegration_UnauthorizedRequest(t *testing.T) {
	server := mockZapierServer()
	defer server.Close()

	z := NewZapierIntegration("test")
	if err := z.Initialize(map[string]interface{}{
		"api_key":  "wrong-api-key",
		"base_url": server.URL,
	}); err != nil {
		t.Fatalf("Failed to initialize Zapier integration: %v", err)
	}

	ctx := context.Background()
	_, err := z.GetZaps(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "401")
}

func TestZapierIntegration_NotFoundRequest(t *testing.T) {
	server := mockZapierServer()
	defer server.Close()

	z := NewZapierIntegration("test")
	if err := z.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": server.URL,
	}); err != nil {
		t.Fatalf("Failed to initialize Zapier integration: %v", err)
	}

	ctx := context.Background()
	_, err := z.GetZapDetails(ctx, "nonexistent")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "404")
}

func TestZapierIntegration_ContextTimeout(t *testing.T) {
	server := mockZapierServer()
	defer server.Close()

	z := NewZapierIntegration("test")
	if err := z.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": server.URL,
	}); err != nil {
		t.Fatalf("Failed to initialize Zapier integration: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
	defer cancel()

	time.Sleep(1 * time.Millisecond) // Ensure timeout occurs
	_, err := z.GetZaps(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "context deadline exceeded")
}

func TestZapierIntegration_ToggleZap(t *testing.T) {
	server := mockZapierServer()
	defer server.Close()

	z := NewZapierIntegration("test")
	if err := z.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": server.URL,
	}); err != nil {
		t.Fatalf("Failed to initialize Zapier integration: %v", err)
	}

	ctx := context.Background()
	err := z.ToggleZap(ctx, "123", true)
	require.NoError(t, err)
}

func TestZapierIntegration_CreateZap(t *testing.T) {
	server := mockZapierServer()
	defer server.Close()

	z := NewZapierIntegration("test")
	if err := z.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": server.URL,
	}); err != nil {
		t.Fatalf("Failed to initialize Zapier integration: %v", err)
	}

	ctx := context.Background()
	zapID, err := z.CreateZap(ctx, "New Test Zap", "Test Description")
	require.NoError(t, err)
	assert.NotEmpty(t, zapID)
}

func TestZapierIntegration_GetFolders(t *testing.T) {
	server := mockZapierServer()
	defer server.Close()

	z := NewZapierIntegration("test")
	if err := z.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": server.URL,
	}); err != nil {
		t.Fatalf("Failed to initialize Zapier integration: %v", err)
	}

	ctx := context.Background()
	folders, err := z.GetFolders(ctx)
	require.NoError(t, err)
	assert.NotNil(t, folders)
}

func TestZapierIntegration_CreateFolder(t *testing.T) {
	server := mockZapierServer()
	defer server.Close()

	z := NewZapierIntegration("test")
	if err := z.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": server.URL,
	}); err != nil {
		t.Fatalf("Failed to initialize Zapier integration: %v", err)
	}

	ctx := context.Background()
	folderID, err := z.CreateFolder(ctx, "Test Folder", "")
	require.NoError(t, err)
	assert.NotEmpty(t, folderID)
}

func TestZapierIntegration_GetConnectedApps(t *testing.T) {
	server := mockZapierServer()
	defer server.Close()

	z := NewZapierIntegration("test")
	if err := z.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": server.URL,
	}); err != nil {
		t.Fatalf("Failed to initialize Zapier integration: %v", err)
	}

	ctx := context.Background()
	apps, err := z.GetConnectedApps(ctx)
	require.NoError(t, err)
	assert.NotNil(t, apps)
}

func TestZapierIntegration_GetRecentTasks(t *testing.T) {
	server := mockZapierServer()
	defer server.Close()

	z := NewZapierIntegration("test")
	if err := z.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": server.URL,
	}); err != nil {
		t.Fatalf("Failed to initialize Zapier integration: %v", err)
	}

	ctx := context.Background()
	tasks, err := z.GetRecentTasks(ctx, 10)
	require.NoError(t, err)
	assert.NotNil(t, tasks)
}

func TestZapierIntegration_GetErroredTasks(t *testing.T) {
	server := mockZapierServer()
	defer server.Close()

	z := NewZapierIntegration("test")
	if err := z.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": server.URL,
	}); err != nil {
		t.Fatalf("Failed to initialize Zapier integration: %v", err)
	}

	ctx := context.Background()
	tasks, err := z.GetErroredTasks(ctx, 10)
	require.NoError(t, err)
	assert.NotNil(t, tasks)
}

func TestZapierIntegration_RetryTask(t *testing.T) {
	server := mockZapierServer()
	defer server.Close()

	z := NewZapierIntegration("test")
	if err := z.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": server.URL,
	}); err != nil {
		t.Fatalf("Failed to initialize Zapier integration: %v", err)
	}

	ctx := context.Background()
	err := z.RetryTask(ctx, "task123")
	require.NoError(t, err)
}

func TestZapierIntegration_GetNotifications(t *testing.T) {
	server := mockZapierServer()
	defer server.Close()

	z := NewZapierIntegration("test")
	if err := z.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": server.URL,
	}); err != nil {
		t.Fatalf("Failed to initialize Zapier integration: %v", err)
	}

	ctx := context.Background()
	notifications, err := z.GetNotifications(ctx, 10)
	require.NoError(t, err)
	assert.NotNil(t, notifications)
}

func TestZapierIntegration_MarkNotificationAsRead(t *testing.T) {
	server := mockZapierServer()
	defer server.Close()

	z := NewZapierIntegration("test")
	if err := z.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": server.URL,
	}); err != nil {
		t.Fatalf("Failed to initialize Zapier integration: %v", err)
	}

	ctx := context.Background()
	err := z.MarkNotificationAsRead(ctx, "notif123")
	require.NoError(t, err)
}

func TestZapierIntegration_CreateWebhook(t *testing.T) {
	server := mockZapierServer()
	defer server.Close()

	z := NewZapierIntegration("test")
	if err := z.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": server.URL,
	}); err != nil {
		t.Fatalf("Failed to initialize Zapier integration: %v", err)
	}

	ctx := context.Background()
	webhook, err := z.CreateWebhook(ctx, "Test Webhook")
	require.NoError(t, err)
	assert.NotNil(t, webhook)
}

func TestZapierIntegration_DeleteWebhook(t *testing.T) {
	server := mockZapierServer()
	defer server.Close()

	z := NewZapierIntegration("test")
	if err := z.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": server.URL,
	}); err != nil {
		t.Fatalf("Failed to initialize Zapier integration: %v", err)
	}

	ctx := context.Background()
	err := z.DeleteWebhook(ctx, "webhook123")
	require.NoError(t, err)
}

func TestZapierIntegration_TestWebhook(t *testing.T) {
	server := mockZapierServer()
	defer server.Close()

	z := NewZapierIntegration("test")
	if err := z.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": server.URL,
	}); err != nil {
		t.Fatalf("Failed to initialize Zapier integration: %v", err)
	}

	ctx := context.Background()
	payload := map[string]interface{}{
		"test": "data",
	}
	err := z.TestWebhook(ctx, "webhook123", payload)
	require.NoError(t, err)
}

func TestZapierIntegration_MoveZapToFolder(t *testing.T) {
	server := mockZapierServer()
	defer server.Close()

	z := NewZapierIntegration("test")
	if err := z.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": server.URL,
	}); err != nil {
		t.Fatalf("Failed to initialize Zapier integration: %v", err)
	}

	ctx := context.Background()
	err := z.MoveZapToFolder(ctx, "zap123", "folder123")
	require.NoError(t, err)
}

// Add more mock endpoints to the mockZapierServer
func init() {
	oldHandler := mockZapierServer().Config.Handler
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/zaps/123/toggle":
			if r.Method == http.MethodPut {
				w.WriteHeader(http.StatusOK)
			}
		case "/zaps/create":
			if r.Method == http.MethodPost {
				if err := json.NewEncoder(w).Encode(map[string]string{"id": "new-zap-123"}); err != nil {
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
			}
		case "/folders":
			folders := []ZapierFolder{
				{
					ID:        "folder1",
					Name:      "Test Folder",
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
					ZapCount:  5,
				},
			}
			if err := json.NewEncoder(w).Encode(folders); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
		case "/folders/create":
			if err := json.NewEncoder(w).Encode(map[string]string{"id": "new-folder-123"}); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
		case "/apps":
			apps := []ZapierApp{
				{
					ID:          "app1",
					Name:        "Test App",
					Slug:        "test-app",
					Description: "Test Description",
					Status:      "connected",
					ConnectedAt: time.Now(),
				},
			}
			if err := json.NewEncoder(w).Encode(apps); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
		case "/tasks/recent":
			fallthrough
		case "/tasks/errored":
			tasks := []ZapierTask{
				{
					ID:       "task1",
					ZapID:    "123",
					Status:   "error",
					Duration: 1000,
				},
			}
			if err := json.NewEncoder(w).Encode(tasks); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
		case "/tasks/retry":
			w.WriteHeader(http.StatusOK)
		case "/notifications":
			notifications := []ZapierNotification{
				{
					ID:      "notif1",
					Type:    "zap_error",
					Message: "Test notification",
				},
			}
			if err := json.NewEncoder(w).Encode(notifications); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
		case "/notifications/mark-read":
			w.WriteHeader(http.StatusOK)
		case "/webhooks":
			fallthrough
		case "/webhooks/create":
			webhook := &ZapierWebhook{
				ID:          "webhook1",
				URL:         "https://test.com/webhook",
				Description: "Test webhook",
				CreatedAt:   time.Now(),
			}
			if err := json.NewEncoder(w).Encode(webhook); err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
		case "/webhooks/delete":
			w.WriteHeader(http.StatusOK)
		case "/webhooks/test":
			w.WriteHeader(http.StatusOK)
		case "/zaps/move":
			w.WriteHeader(http.StatusOK)
		default:
			oldHandler.ServeHTTP(w, r)
		}
	})
}
