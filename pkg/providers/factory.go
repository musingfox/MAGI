package providers

import (
	"fmt"
	"sync"
)

// Factory manages provider registration and retrieval
type Factory struct {
	providers map[string]Provider
	mu        sync.RWMutex
}

var (
	// globalFactory is the singleton instance
	globalFactory *Factory
	once          sync.Once
)

// NewFactory creates a new provider factory
func NewFactory() *Factory {
	return &Factory{
		providers: make(map[string]Provider),
	}
}

// GetFactory returns the global factory instance
func GetFactory() *Factory {
	once.Do(func() {
		globalFactory = NewFactory()
	})
	return globalFactory
}

// Register registers a provider with the factory
func (f *Factory) Register(name string, provider Provider) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if _, exists := f.providers[name]; exists {
		return fmt.Errorf("provider %s is already registered", name)
	}

	f.providers[name] = provider
	return nil
}

// Get retrieves a provider by name
func (f *Factory) Get(name string) (Provider, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()

	provider, exists := f.providers[name]
	if !exists {
		return nil, fmt.Errorf("provider %s not found", name)
	}

	return provider, nil
}

// List returns all registered provider names
func (f *Factory) List() []string {
	f.mu.RLock()
	defer f.mu.RUnlock()

	names := make([]string, 0, len(f.providers))
	for name := range f.providers {
		names = append(names, name)
	}
	return names
}

// Unregister removes a provider from the factory
func (f *Factory) Unregister(name string) {
	f.mu.Lock()
	defer f.mu.Unlock()

	delete(f.providers, name)
}
