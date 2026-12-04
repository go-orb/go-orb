package server

import "sync"

// Registry is an instance-scoped, thread-safe registry of server entrypoint
// plugins, middlewares, and handlers.
type Registry struct {
	mu          sync.RWMutex
	plugins     map[string]EntrypointProvider
	pluginsNew  map[string]EntrypointNew
	middlewares map[string]MiddlewareProvider
	handlers    map[string]RegistrationFunc
}

// NewRegistry creates a new isolated server Registry.
func NewRegistry() *Registry {
	return &Registry{
		plugins:     make(map[string]EntrypointProvider),
		pluginsNew:  make(map[string]EntrypointNew),
		middlewares: make(map[string]MiddlewareProvider),
		handlers:    make(map[string]RegistrationFunc),
	}
}

// RegisterPlugin registers a config-driven entrypoint provider by name.
func (r *Registry) RegisterPlugin(name string, p EntrypointProvider) bool {
	if r == nil || p == nil {
		return false
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.plugins[name]; exists {
		return false
	}

	r.plugins[name] = p

	return true
}

// GetPlugin returns the entrypoint provider registered under name.
func (r *Registry) GetPlugin(name string) (EntrypointProvider, bool) {
	if r == nil {
		return nil, false
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.plugins[name]

	return p, ok
}

// RegisterPluginNew registers a functional-config entrypoint constructor by name.
func (r *Registry) RegisterPluginNew(name string, fn EntrypointNew) bool {
	if r == nil || fn == nil {
		return false
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.pluginsNew[name]; exists {
		return false
	}

	r.pluginsNew[name] = fn

	return true
}

// GetPluginNew returns the functional entrypoint constructor registered under name.
func (r *Registry) GetPluginNew(name string) (EntrypointNew, bool) {
	if r == nil {
		return nil, false
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	fn, ok := r.pluginsNew[name]

	return fn, ok
}

// RegisterMiddleware registers a server middleware provider by name.
func (r *Registry) RegisterMiddleware(name string, p MiddlewareProvider) bool {
	if r == nil || p == nil {
		return false
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.middlewares[name]; exists {
		return false
	}

	r.middlewares[name] = p

	return true
}

// GetMiddleware returns the middleware provider registered under name.
func (r *Registry) GetMiddleware(name string) (MiddlewareProvider, bool) {
	if r == nil {
		return nil, false
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.middlewares[name]

	return p, ok
}

// RegisterHandler registers a handler registration function by name.
func (r *Registry) RegisterHandler(name string, h RegistrationFunc) bool {
	if r == nil || h == nil {
		return false
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.handlers[name]; exists {
		return false
	}

	r.handlers[name] = h

	return true
}

// GetHandler returns the handler registration function registered under name.
func (r *Registry) GetHandler(name string) (RegistrationFunc, bool) {
	if r == nil {
		return nil, false
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	h, ok := r.handlers[name]

	return h, ok
}
