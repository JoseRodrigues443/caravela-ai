package api

import (
	"bufio"
	"caravela-ai/src/core/database"
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"caravela-ai/src/scheduler"

	httpSwagger "github.com/swaggo/http-swagger"
)

// Server represents the API server
type Server struct {
	handler   *Handler
	mux       *http.ServeMux
	addr      string
	wsHub     *WebSocketHub
	scheduler *scheduler.Scheduler
}

// schedulerWSHubWrapper adapts api.WebSocketHub to scheduler.WebSocketHub interface
type schedulerWSHubWrapper struct {
	hub *WebSocketHub
}

func (w *schedulerWSHubWrapper) BroadcastNotification(notification scheduler.NotificationMessage) {
	if w.hub == nil {
		return
	}
	w.hub.BroadcastNotification(NotificationMessage{
		Type:      notification.Type,
		Message:   notification.Message,
		Data:      notification.Data,
		Timestamp: notification.Timestamp,
	})
}

// NewServer creates a new API server
func NewServer(repo *database.Repository, store database.DataStore, addr string) *Server {
	wsHub := NewWebSocketHub()

	hubWrapper := &schedulerWSHubWrapper{hub: wsHub}
	sched := scheduler.NewScheduler(store, hubWrapper, 5)

	handler := NewHandler(repo, store, sched)
	handler.SetWebSocketHub(wsHub)
	sched.SetFetchSuccessHook(func(ctx context.Context, result scheduler.FetchResult) {
		if handler.rag != nil {
			handler.rag.ScheduleAfterFetch()
			log.Printf("RAG analysis scheduled after fetch (service %d, %s)", result.ServiceID, result.IntegrationType)
		}
		handler.OnFetchSuccessTriggerWorkflows(ctx, result)
	})
	mux := http.NewServeMux()

	s := &Server{
		handler:   handler,
		mux:       mux,
		addr:      addr,
		wsHub:     wsHub,
		scheduler: sched,
	}

	s.setupRoutes()
	return s
}

// setupRoutes configures all API routes using Go 1.22 pattern matching
func (s *Server) setupRoutes() {
	// Swagger documentation
	s.mux.HandleFunc("GET /swagger/", httpSwagger.WrapHandler)

	// Health check
	s.mux.HandleFunc("GET /api/health", s.handler.HealthCheck)

	// Stats endpoint
	s.mux.HandleFunc("GET /api/stats", s.handler.GetStats)

	// Issues endpoints
	s.mux.HandleFunc("GET /api/issues", s.handler.GetIssues)
	s.mux.HandleFunc("GET /api/issues/{id}", s.handler.GetIssueByID)

	// Pull requests endpoints
	s.mux.HandleFunc("GET /api/pull-requests", s.handler.GetPullRequests)
	s.mux.HandleFunc("GET /api/pull-requests/{id}", s.handler.GetPullRequestByID)

	// Work items endpoints
	s.mux.HandleFunc("GET /api/work-items", s.handler.GetWorkItems)

	// Notifications endpoints
	s.mux.HandleFunc("GET /api/notifications", s.handler.GetNotifications)
	s.mux.HandleFunc("GET /api/notifications/recent", s.handler.GetRecentNotifications)

	// Messages endpoints
	s.mux.HandleFunc("GET /api/messages", s.handler.GetMessages)

	// Channels endpoints
	s.mux.HandleFunc("GET /api/channels", s.handler.GetChannels)

	// AI endpoints
	s.mux.HandleFunc("GET /api/ai/suggestions", s.handler.GetAISuggestions)
	s.mux.HandleFunc("GET /api/ai/settings", s.handler.GetAISettings)
	s.mux.HandleFunc("PUT /api/ai/settings", s.handler.UpdateAISettings)

	// New AI v1 endpoints
	s.mux.HandleFunc("POST /api/v1/ai/suggest-actions", s.handler.aiHandler.SuggestActions)
	s.mux.HandleFunc("POST /api/v1/ai/suggest-actions/batch", s.handler.aiHandler.BatchSuggestActions)
	s.mux.HandleFunc("POST /api/v1/ai/complete", s.handler.aiHandler.Complete)
	s.mux.HandleFunc("GET /api/v1/ai/models/recommended-pulls", s.handler.aiHandler.GetRecommendedPulls)
	s.mux.HandleFunc("GET /api/v1/ai/resources", s.handler.aiHandler.GetResourceStats)
	s.mux.HandleFunc("GET /api/v1/ai/models", s.handler.aiHandler.GetModels)
	s.mux.HandleFunc("GET /api/v1/ai/health", s.handler.aiHandler.HealthCheck)
	s.mux.HandleFunc("POST /api/v1/ai/models/pull", s.handler.aiHandler.PullModel)
	s.mux.HandleFunc("POST /api/v1/ai/models/delete", s.handler.aiHandler.DeleteAIModel)
	s.mux.HandleFunc("PUT /api/v1/ai/settings", s.handler.aiHandler.UpdateSettings)
	s.mux.HandleFunc("GET /api/v1/ai/settings", s.handler.aiHandler.GetSettings)
	s.mux.HandleFunc("GET /api/v1/ai/suggestions", s.handler.ListAISuggestionsV1)
	s.mux.HandleFunc("PATCH /api/v1/ai/suggestions/{id}", s.handler.PatchAISuggestionV1)
	s.mux.HandleFunc("POST /api/v1/ai/rag/chat", s.handler.PostRAGChat)

	// Integration management endpoints
	s.mux.HandleFunc("GET /api/integrations/schemas", s.handler.GetIntegrationSchemas)
	s.mux.HandleFunc("GET /api/integrations/schemas/{type}", s.handler.GetIntegrationSchema)
	s.mux.HandleFunc("GET /api/integrations/services", s.handler.GetServices)
	s.mux.HandleFunc("GET /api/integrations/services/{id}", s.handler.GetServiceByID)
	s.mux.HandleFunc("POST /api/integrations/services", s.handler.RegisterService)
	s.mux.HandleFunc("PUT /api/integrations/services/{id}", s.handler.UpdateService)
	s.mux.HandleFunc("DELETE /api/integrations/services/{id}", s.handler.DeleteService)

	// Integration settings endpoints
	s.mux.HandleFunc("GET /api/services/{id}/settings", s.handler.GetIntegrationSettings)
	s.mux.HandleFunc("POST /api/services/{id}/settings", s.handler.CreateIntegrationSettings)
	s.mux.HandleFunc("PUT /api/services/{id}/settings", s.handler.UpdateIntegrationSettings)
	s.mux.HandleFunc("DELETE /api/services/{id}/settings", s.handler.DeleteIntegrationSettings)
	s.mux.HandleFunc("GET /api/integration-settings", s.handler.GetAllIntegrationSettings)

	// Manual fetch trigger endpoint
	s.mux.HandleFunc("POST /api/services/{id}/fetch", s.handler.TriggerFetch)
	s.mux.HandleFunc("GET /api/services/{id}/actions", s.handler.GetServiceActions)
	s.mux.HandleFunc("POST /api/services/{id}/actions", s.handler.ExecuteServiceAction)

	// Agent workflows (AI plans + integration actions)
	s.mux.HandleFunc("GET /api/workflows/library", s.handler.GetWorkflowLibrary)
	s.mux.HandleFunc("GET /api/workflows", s.handler.ListWorkflows)
	s.mux.HandleFunc("POST /api/workflows", s.handler.CreateWorkflow)
	s.mux.HandleFunc("GET /api/workflows/{id}", s.handler.GetWorkflow)
	s.mux.HandleFunc("PUT /api/workflows/{id}", s.handler.UpdateWorkflow)
	s.mux.HandleFunc("DELETE /api/workflows/{id}", s.handler.DeleteWorkflow)
	s.mux.HandleFunc("POST /api/workflows/{id}/run", s.handler.RunWorkflow)

	// Dev Mode endpoints
	s.mux.HandleFunc("GET /api/dev/logs", s.handler.GetDevLogs)
	s.mux.HandleFunc("DELETE /api/dev/logs", s.handler.DeleteDevLogs)
	s.mux.HandleFunc("GET /api/dev/tables", s.handler.GetDevTables)
	s.mux.HandleFunc("GET /api/dev/dataset/{table}", s.handler.GetDevTableData)

	// WebSocket endpoint for real-time notifications
	s.mux.HandleFunc("GET /api/ws", s.wsHub.HandleWebSocket)
}

// Start starts the HTTP server
func (s *Server) Start() error {
	// Start WebSocket hub
	go s.wsHub.Run()

	// Start scheduler
	if err := s.scheduler.Start(context.Background()); err != nil {
		log.Printf("Warning: Failed to start scheduler: %v", err)
	}

	if s.handler.rag != nil {
		go s.handler.rag.StartBackground(context.Background(), 10*time.Minute)
	}

	s.handler.StartWorkflowScheduler(context.Background())

	// Ensure all existing services have integration settings
	if err := s.handler.EnsureIntegrationSettings(); err != nil {
		log.Printf("Warning: Failed to ensure integration settings: %v", err)
	}

	// Wrap the mux with middleware
	handler := corsMiddleware(loggingMiddleware(s.mux))

	server := &http.Server{
		Addr:         s.addr,
		Handler:      handler,
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	log.Printf("Starting API server on %s", s.addr)
	log.Printf("WebSocket endpoint available at ws://%s/api/ws", s.addr)
	return server.ListenAndServe()
}

// StartWithGracefulShutdown starts the server with graceful shutdown support
func (s *Server) StartWithGracefulShutdown(ctx context.Context) error {
	// Start WebSocket hub
	go s.wsHub.Run()

	// Start scheduler
	if err := s.scheduler.Start(ctx); err != nil {
		log.Printf("Warning: Failed to start scheduler: %v", err)
	}
	defer s.scheduler.Stop()

	if s.handler.rag != nil {
		go s.handler.rag.StartBackground(context.Background(), 10*time.Minute)
	}

	s.handler.StartWorkflowScheduler(context.Background())

	// Ensure all existing services have integration settings
	if err := s.handler.EnsureIntegrationSettings(); err != nil {
		log.Printf("Warning: Failed to ensure integration settings: %v", err)
	}

	// Wrap the mux with middleware
	handler := corsMiddleware(loggingMiddleware(s.mux))

	server := &http.Server{
		Addr:         s.addr,
		Handler:      handler,
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Channel to listen for errors from the server
	serverErrors := make(chan error, 1)

	// Start the server in a goroutine
	go func() {
		log.Printf("Starting API server on %s", s.addr)
		log.Printf("Swagger UI available at http://%s/swagger/index.html", s.addr)
		serverErrors <- server.ListenAndServe()
	}()

	// Block until we receive a signal or an error
	select {
	case err := <-serverErrors:
		return fmt.Errorf("server error: %w", err)
	case <-ctx.Done():
		log.Println("Shutting down server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}

// loggingMiddleware logs HTTP requests
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Create a custom response writer to capture status code
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(rw, r)

		duration := time.Since(start)
		log.Printf(
			"%s %s %d %s",
			r.Method,
			r.URL.Path,
			rw.statusCode,
			duration,
		)
	})
}

// corsMiddleware adds CORS headers for Tauri frontend
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Allow requests from Tauri (tauri://localhost and localhost)
		origin := r.Header.Get("Origin")
		if origin == "" {
			origin = "*"
		}

		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "3600")

		// Handle preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// Hijack implements http.Hijacker interface for WebSocket support
func (rw *responseWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if hijacker, ok := rw.ResponseWriter.(http.Hijacker); ok {
		return hijacker.Hijack()
	}
	return nil, nil, fmt.Errorf("underlying ResponseWriter does not support hijacking")
}
