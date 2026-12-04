package log

import (
	"context"
	"log/slog"
	"sync"
)

// Provider can be started/stopped and it returns a slog.Handler on request.
// Providers must be cacheable - there will be always one Provider for a given type AND config.
type Provider interface {
	// Key must return a unique key for the cache,
	// this should be unique for this Provider with its config.
	Key() string

	Start() error
	Stop(ctx context.Context) error

	Handler() (slog.Handler, error)
}

// ProviderType is the struct that wraps the interface, so we don't have to pass interfaces everywhere.
type ProviderType struct {
	Provider
}

// ProviderFunc is the function a Plugin must provide which returns a Provider encapsulated into a ProviderType.
type ProviderFunc func(section []string, configs map[string]any, opts ...Option) (ProviderType, error)

// PluginRegistration pairs a plugin name with its ProviderFunc for NewRegistry.
type PluginRegistration struct {
	Name    string
	Factory ProviderFunc
}

// Registry is an instance-scoped, thread-safe registry and cache of log plugins.
type Registry struct {
	mu      sync.Mutex
	plugins map[string]ProviderFunc
	cache   map[string]ProviderType
}

// NewRegistry creates a new log plugin registry pre-populated with any given plugins.
func NewRegistry(regs ...PluginRegistration) *Registry {
	r := &Registry{
		plugins: make(map[string]ProviderFunc, len(regs)),
		cache:   make(map[string]ProviderType),
	}

	for _, reg := range regs {
		if reg.Factory != nil {
			r.Register(reg.Name, reg.Factory)
		}
	}

	return r
}

// Register makes a plugin available by the provided name.
// It returns false if a plugin with that name has already been registered,
// in which case the first registration is kept.
func (r *Registry) Register(name string, pFunc ProviderFunc) bool {
	if r == nil || pFunc == nil {
		return false
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.plugins[name]; exists {
		return false
	}

	r.plugins[name] = pFunc

	return true
}

func (r *Registry) getPlugin(name string) (ProviderFunc, bool) {
	if r == nil {
		return nil, false
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	pf, ok := r.plugins[name]

	return pf, ok
}

func (r *Registry) getOrStartProvider(provider ProviderType) (ProviderType, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	key := provider.Key()
	if cached, ok := r.cache[key]; ok {
		return cached, nil
	}

	err := provider.Start()
	if err != nil {
		return ProviderType{}, err
	}

	r.cache[key] = provider

	return provider, nil
}

func (r *Registry) stopAll(ctx context.Context) {
	if r == nil {
		return
	}

	r.mu.Lock()
	snapshot := r.cache
	r.cache = make(map[string]ProviderType)
	r.mu.Unlock()

	for p, pp := range snapshot {
		err := pp.Stop(ctx)
		if err != nil {
			slog.Error("stopping a logger plugin", "plugin", p, "error", err)
		}
	}
}
