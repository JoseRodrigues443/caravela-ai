package integrations

import (
	"reflect"
	"sort"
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

// RegisteredIntegrationNames returns all registered integration type ids, sorted for stable UI/API ordering.
func RegisteredIntegrationNames() []string {
	registryMutex.RLock()
	defer registryMutex.RUnlock()
	out := make([]string, 0, len(integrationRegistry))
	for name := range integrationRegistry {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// init registers all available integrations
func init() {
	// The integrations will register themselves in their init() functions
	// This ensures loose coupling and allows for easy addition of new integrations
}
