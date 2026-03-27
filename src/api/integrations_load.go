package api

// Import the service package so integration packages register via its blank imports
// (see src/core/service/service_manager.go). Without this, binaries that only link the
// API may not run each integration's init() and GetIntegrationByName can return nil.
import _ "caravela-ai/src/core/service"
