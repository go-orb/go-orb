package registry

import (
	"sync"

	"github.com/go-orb/go-orb/log"
	"github.com/go-orb/go-orb/types"
)

// ProviderFunc is the provider function type used by plugins to create a new registry.
type ProviderFunc func(
	configData map[string]any,
	components *types.Components,
	logger log.Logger,
	opts ...Option,
) (Type, error)

// PluginRegistration pairs a registry plugin name with its ProviderFunc.
type PluginRegistration struct {
	Name    string
	Factory ProviderFunc
}

// Factory is an instance-scoped, thread-safe registry of service-discovery plugins.
type Factory struct {
	mu      sync.RWMutex
	plugins map[string]ProviderFunc
}

// NewFactory creates a new registry Factory pre-populated with any given plugins.
func NewFactory(regs ...PluginRegistration) *Factory {
	f := &Factory{
		plugins: make(map[string]ProviderFunc, len(regs)),
	}

	for _, reg := range regs {
		if reg.Factory != nil {
			f.Register(reg.Name, reg.Factory)
		}
	}

	return f
}

// Register adds a registry plugin by name. Returns false if already registered.
func (f *Factory) Register(name string, factory ProviderFunc) bool {
	if f == nil || factory == nil {
		return false
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	if _, exists := f.plugins[name]; exists {
		return false
	}

	f.plugins[name] = factory

	return true
}

// Get returns the factory registered under name.
func (f *Factory) Get(name string) (ProviderFunc, bool) {
	if f == nil {
		return nil, false
	}

	f.mu.RLock()
	defer f.mu.RUnlock()

	p, ok := f.plugins[name]

	return p, ok
}
