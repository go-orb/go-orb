package kvstore

import (
	"sync"

	"github.com/go-orb/go-orb/log"
)

// ProviderFunc is provider function type used by plugins to create a new client.
type ProviderFunc func(
	configData map[string]any,
	logger log.Logger,
	opts ...Option,
) (Type, error)

// Registry is an instance-scoped, thread-safe registry of kvstore plugins.
type Registry struct {
	mu      sync.RWMutex
	plugins map[string]ProviderFunc
}

// NewRegistry creates a new isolated kvstore plugin Registry.
func NewRegistry() *Registry {
	return &Registry{
		plugins: make(map[string]ProviderFunc),
	}
}

// Register makes a kvstore plugin available by name. Returns false if already registered.
func (r *Registry) Register(name string, factory ProviderFunc) bool {
	if r == nil || factory == nil {
		return false
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.plugins[name]; exists {
		return false
	}

	r.plugins[name] = factory

	return true
}

// Get returns the kvstore plugin factory registered under name.
func (r *Registry) Get(name string) (ProviderFunc, bool) {
	if r == nil {
		return nil, false
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.plugins[name]

	return p, ok
}
