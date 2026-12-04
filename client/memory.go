package client

import (
	"context"
	"fmt"
	"sync"
)

// MemoryServer is the interface that a memory server has to implement to be accepted by the client.
type MemoryServer interface {
	// Request does the actual call.
	Request(ctx context.Context, infos RequestInfos, req any, result any, opts *CallOptions) error

	// Stream creates a streaming client to the specified service endpoint.
	Stream(ctx context.Context, infos RequestInfos, opts *CallOptions) (StreamIface[any, any], error)
}

// MemoryRegistrar registers and unregisters in-process memory servers.
type MemoryRegistrar interface {
	RegisterMemoryServer(service string, server MemoryServer)
	UnregisterMemoryServer(service string)
}

// MemoryResolver resolves in-process memory servers by service name.
type MemoryResolver interface {
	ResolveMemoryServer(service string) (MemoryServer, error)
}

var (
	_ MemoryRegistrar = (*MemoryBus)(nil)
	_ MemoryResolver  = (*MemoryBus)(nil)
)

// MemoryBus is an instance-scoped, thread-safe bus connecting in-process memory
// servers and memory client transports without global state.
type MemoryBus struct {
	mu      sync.RWMutex
	servers map[string]MemoryServer
}

// NewMemoryBus creates a new isolated MemoryBus.
func NewMemoryBus() *MemoryBus {
	return &MemoryBus{
		servers: make(map[string]MemoryServer),
	}
}

// RegisterMemoryServer registers a memory server for a service.
func (b *MemoryBus) RegisterMemoryServer(service string, server MemoryServer) {
	if b == nil {
		return
	}

	b.mu.Lock()
	b.servers[service] = server
	b.mu.Unlock()
}

// UnregisterMemoryServer unregisters a memory server for a service.
func (b *MemoryBus) UnregisterMemoryServer(service string) {
	if b == nil {
		return
	}

	b.mu.Lock()
	delete(b.servers, service)
	b.mu.Unlock()
}

// ResolveMemoryServer resolves a memory server for a service.
func (b *MemoryBus) ResolveMemoryServer(service string) (MemoryServer, error) {
	if b == nil {
		return nil, fmt.Errorf("memory server not found for service %s", service)
	}

	b.mu.RLock()
	server, ok := b.servers[service]
	b.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("memory server not found for service %s", service)
	}

	return server, nil
}
