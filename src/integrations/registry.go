package integrations

import (
	"reflect"
	"sync"
)

var (
	integrationRegistry = make(map[string]reflect.Type)
	registryMutex       sync.RWMutex
)

// RegisterIntegration registers an integration type with the registry
func RegisterIntegration(name string, integration Integration) {
	registryMutex.Lock()
	defer registryMutex.Unlock()

	integrationRegistry[name] = reflect.TypeOf(integration).Elem()
}

// GetIntegrationByName returns the integration type for a given name
func GetIntegrationByName(name string) reflect.Type {
	registryMutex.RLock()
	defer registryMutex.RUnlock()

	return integrationRegistry[name]
}

// init registers all available integrations
func init() {
	// The integrations will register themselves in their init() functions
	// This ensures loose coupling and allows for easy addition of new integrations
}
