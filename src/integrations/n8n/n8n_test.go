package n8n

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mockN8nServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-N8N-API-KEY") != "test-api-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/api/v1/workflows":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"data": []map[string]string{
					{"id": "wf1", "name": "Demo workflow"},
				},
			})
		case "/api/v1/executions":
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"data": []map[string]interface{}{
					{
						"id":         "ex1",
						"status":     "success",
						"workflowId": "wf1",
						"mode":       "manual",
						"startedAt":  "2025-01-01T12:00:00.000Z",
						"stoppedAt":  "2025-01-01T12:00:01.000Z",
						"finished":   true,
					},
					{
						"id":         "ex2",
						"status":     "error",
						"workflowId": "wf1",
						"mode":       "trigger",
						"startedAt":  "2025-01-01T13:00:00.000Z",
						"stoppedAt":  "2025-01-01T13:00:02.000Z",
						"finished":   true,
					},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func TestN8nIntegration_Initialize(t *testing.T) {
	t.Parallel()
	n := &N8nIntegration{}
	err := n.Initialize(map[string]interface{}{
		"api_key":  "k",
		"base_url": "https://example.com",
	})
	require.NoError(t, err)
	err = n.Initialize(map[string]interface{}{"base_url": "https://x.com"})
	assert.Error(t, err)
}

func TestN8nIntegration_GetWorkItems(t *testing.T) {
	t.Parallel()
	srv := mockN8nServer()
	t.Cleanup(srv.Close)

	n := &N8nIntegration{}
	require.NoError(t, n.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": srv.URL,
	}))

	items, err := n.GetWorkItems(context.Background())
	require.NoError(t, err)
	require.Len(t, items, 2)
	assert.Equal(t, "Demo workflow", items[0].Title)
	assert.Equal(t, "n8n", items[0].Source)
	assert.Equal(t, "success", items[0].Status)
}

func TestN8nIntegration_GetNotifications_errorsOnly(t *testing.T) {
	t.Parallel()
	srv := mockN8nServer()
	t.Cleanup(srv.Close)

	n := &N8nIntegration{}
	require.NoError(t, n.Initialize(map[string]interface{}{
		"api_key":  "test-api-key",
		"base_url": srv.URL,
	}))

	notifs, err := n.GetNotifications(context.Background())
	require.NoError(t, err)
	require.Len(t, notifs, 1)
	assert.Equal(t, "ex2", notifs[0].ID)
	assert.Equal(t, "workflow_error", notifs[0].Type)
}

func TestN8nIntegration_ExecuteAction_triggerWebhook(t *testing.T) {
	t.Parallel()
	wh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(wh.Close)

	n := &N8nIntegration{}
	require.NoError(t, n.Initialize(map[string]interface{}{
		"api_key":  "x",
		"base_url": "https://example.com",
	}))

	res, err := n.ExecuteAction(context.Background(), "trigger_webhook", map[string]interface{}{
		"webhook_url": wh.URL,
		"data":        map[string]string{"hello": "world"},
	})
	require.NoError(t, err)
	require.True(t, res.Success)
}

func TestN8nIntegration_GetSchema(t *testing.T) {
	t.Parallel()
	n := &N8nIntegration{}
	s := n.GetSchema()
	assert.Equal(t, "n8n", s.Type)
	assert.NotEmpty(t, s.Actions)
}
