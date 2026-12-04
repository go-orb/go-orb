// Package client provides an interface and helpers for go-orb clients.
package client

import (
	"context"
	"errors"
	"fmt"

	"log/slog"

	"github.com/go-orb/go-orb/cli"
	"github.com/go-orb/go-orb/config"
	"github.com/go-orb/go-orb/log"
	"github.com/go-orb/go-orb/registry"
	"github.com/go-orb/go-orb/types"
)

// ComponentType is the client component type name.
const ComponentType = "client"

// Client is the interface for clients.
type Client interface {
	types.Component

	// Config returns the internal config, this is for tests.
	Config() Config

	// With closes all transports and configures the client with the given options.
	With(opts ...Option) error

	// SelectService selects a service node.
	// Returns:
	// - address
	// - transport
	// - error
	SelectService(ctx context.Context, service string, opts ...CallOption) (string, string, error)

	// Request does the actual call.
	Request(ctx context.Context, service string, endpoint string, req any, result any, opts ...CallOption) error

	// Stream creates a streaming client to the specified service endpoint.
	Stream(ctx context.Context, service string, endpoint string, opts ...CallOption) (StreamIface[any, any], error)
}

// Type is the client type it is returned when you use ProvideClient
// which selects a client to use based on the plugin configuration.
type Type struct {
	Client
}

// RequestInfosKey is the key for the request infos in the context.
type RequestInfosKey struct{}

// RequestInfos contains the request infos.
type RequestInfos struct {
	Service   string
	Endpoint  string
	Transport string
	Address   string
}

// RequestInfo returns the request infos from the context.
// The second return value is false when the context carries no request infos.
func RequestInfo(ctx context.Context) (RequestInfos, bool) {
	v, ok := ctx.Value(RequestInfosKey{}).(*RequestInfos)
	if !ok || v == nil {
		return RequestInfos{}, false
	}

	return *v, true
}

// Request is a typesafe shortcut for making a request.
//
// Example:
//
// resp , err := client.Request[FooResponse](context.Background(), cli, "service1", "Say.Hello", fooRequest)
//
// Response will be of type *FooResponse.
func Request[TResp any, TReq any](
	ctx context.Context,
	client Client,
	service string,
	endpoint string,
	req TReq,
	opts ...CallOption,
) (*TResp, error) {
	result := new(TResp)

	err := client.Request(ctx, service, endpoint, req, result, opts...)

	return result, err
}

// New creates a new client instance with the implementation from cfg.Plugin using this Registry.
func (r *Registry) New(
	configData map[string]any,
	components *types.Components,
	logger log.Logger,
	reg registry.Type,
	opts ...Option,
) (Type, error) {
	cfg := NewConfig(opts...)

	err := config.Parse(nil, DefaultConfigSection, configData, &cfg)
	if err != nil && !errors.Is(err, config.ErrNoSuchKey) {
		return Type{}, err
	}

	if cfg.Plugin == "" {
		logger.Warn("empty client plugin, using the default", "default", DefaultClientPlugin)
		cfg.Plugin = DefaultClientPlugin
	}

	provider, ok := r.GetPlugin(cfg.Plugin)
	if !ok {
		return Type{}, fmt.Errorf("client plugin (%s) not found, did you register it?", cfg.Plugin)
	}

	// Configure the logger.
	cLogger, err := logger.WithConfig([]string{DefaultConfigSection}, configData)
	if err != nil {
		return Type{}, err
	}

	cLogger = cLogger.With(slog.String("component", ComponentType), slog.String("plugin", cfg.Plugin))

	if cfg.Middlewares == nil {
		opts = append([]Option{WithClientMiddlewareResolver(r)}, opts...)
	}

	return provider(configData, components, cLogger, reg, opts...)
}

// Provide creates a new client instance using this Registry.
func (r *Registry) Provide(
	svcCtx *cli.ServiceContextWithConfig,
	components *types.Components,
	logger log.Logger,
	reg registry.Type,
	opts ...Option,
) (Type, error) {
	return r.New(svcCtx.Config(), components, logger, reg, opts...)
}
