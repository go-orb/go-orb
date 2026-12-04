package client

import (
	"context"

	"github.com/go-orb/go-orb/log"
	"github.com/go-orb/go-orb/types"
)

// MiddlewareComponentType is returned when you call SomeMiddleware.Type().
const MiddlewareComponentType = "middleware"

// MiddlewareConfig is the basic config for every middleware.
type MiddlewareConfig struct {
	Name string `json:"name" yaml:"name"`
}

// MiddlewareRequestHandler is the middleware handler for client.Request without a codec in between.
type MiddlewareRequestHandler func(ctx context.Context, service string, endpoint string, req any, result any, opts *CallOptions) error

// Middleware is the middleware for clients.
type Middleware interface {
	types.Component

	Request(
		next MiddlewareRequestHandler,
	) MiddlewareRequestHandler
}

// MiddlewareFactory is used to create a new client Middleware.
type MiddlewareFactory func(config map[string]any, client Type, logger log.Logger) (Middleware, error)

// MiddlewareResolver resolves client middleware factories by name.
type MiddlewareResolver interface {
	GetMiddleware(name string) (MiddlewareFactory, bool)
}
