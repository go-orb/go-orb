package client

import (
	"sync"

	"github.com/go-orb/go-orb/log"
	"github.com/go-orb/go-orb/registry"
	"github.com/go-orb/go-orb/types"
)

// ProviderFunc is provider function type used by plugins to create a new client.
type ProviderFunc func(
	configData map[string]any,
	components *types.Components,
	logger log.Logger,
	registry registry.Type,
	opts ...Option,
) (Type, error)

var _ MiddlewareResolver = (*Registry)(nil)

// Registry is an instance-scoped, thread-safe registry of client plugins and middlewares.
type Registry struct {
	mu          sync.RWMutex
	plugins     map[string]ProviderFunc
	middlewares map[string]MiddlewareFactory
}

// NewRegistry creates a new isolated client Registry.
func NewRegistry() *Registry {
	return &Registry{
		plugins:     make(map[string]ProviderFunc),
		middlewares: make(map[string]MiddlewareFactory),
	}
}

// RegisterPlugin makes a client plugin available by name. Returns false if already registered.
func (r *Registry) RegisterPlugin(name string, factory ProviderFunc) bool {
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

// GetPlugin returns the client plugin factory registered under name.
func (r *Registry) GetPlugin(name string) (ProviderFunc, bool) {
	if r == nil {
		return nil, false
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.plugins[name]

	return p, ok
}

// RegisterMiddleware makes a client middleware factory available by name.
func (r *Registry) RegisterMiddleware(name string, factory MiddlewareFactory) bool {
	if r == nil || factory == nil {
		return false
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.middlewares[name]; exists {
		return false
	}

	r.middlewares[name] = factory

	return true
}

// GetMiddleware returns the middleware factory registered under name.
func (r *Registry) GetMiddleware(name string) (MiddlewareFactory, bool) {
	if r == nil {
		return nil, false
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	m, ok := r.middlewares[name]

	return m, ok
}
