// Package server provides the go-orb server. It is responsible for managing
// entrypoints.
package server

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/hashicorp/go-multierror"

	"github.com/go-orb/go-orb/cli"
	"github.com/go-orb/go-orb/config"
	"github.com/go-orb/go-orb/log"
	"github.com/go-orb/go-orb/registry"
	"github.com/go-orb/go-orb/types"
	"github.com/go-orb/go-orb/util/container"
)

var _ types.Component = (*Server)(nil)

// ComponentType is the server component type name.
const ComponentType = "server"

// Server is responsible for managing entrypoints. Entrypoints are the actual
// servers that bind to a port and accept connections. Entrypoints can be dynamically configured.
//
// For more info look at the entrypoint types.
type Server struct {
	// entrypoints are all created entrypoints.
	// All entrypoints will be started upon call of the Start method.
	entrypoints *container.Map[string, Entrypoint]
}

// New creates a new server using this Registry.
//
//nolint:funlen,gocyclo,gocognit,cyclop
func (r *Registry) New(
	name string,
	version string,
	configData map[string]any,
	logger log.Logger,
	reg registry.Type,
	opts ...ConfigOption,
) (Server, error) {
	cfg := NewConfig(opts...)

	err := config.Parse(nil, DefaultConfigSection, configData, &cfg)
	if err != nil && !errors.Is(err, config.ErrNoSuchKey) {
		return Server{}, err
	}

	// Configure Middlewares.
	mws := []Middleware{}

	for idx, cfgMw := range cfg.Middlewares {
		pFunc, ok := r.GetMiddleware(cfgMw.Plugin)
		if !ok {
			return Server{}, fmt.Errorf("%w: '%s', did you register it?", ErrUnknownMiddleware, cfgMw.Plugin)
		}

		mw, err := pFunc([]string{DefaultConfigSection, "middlewares", strconv.Itoa(idx)}, "", configData, logger)
		if err != nil {
			return Server{}, err
		}

		mws = append(mws, mw)
	}

	// Get handlers.
	handlers := []RegistrationFunc{}

	for _, k := range cfg.Handlers {
		h, ok := r.GetHandler(k)
		if !ok {
			return Server{}, fmt.Errorf("%w: '%s', did you register it?", ErrUnknownHandler, k)
		}

		handlers = append(handlers, h)
	}

	// Configure entrypoints.
	eps := container.NewMap[string, Entrypoint]()

	if len(cfg.functionalEntrypoints) == 0 && len(cfg.Entrypoints) == 0 {
		cfg.Entrypoints = map[string]EntrypointConfig{
			"memory": {Plugin: "memory", Enabled: true},
			"grpcs":  {Plugin: "grpc", Enabled: true},
		}
	}

	for epName, cfgNewEp := range cfg.functionalEntrypoints {
		if cfgNewEp.config().Codecs == nil && cfg.Codecs != nil {
			cfgNewEp.config().Codecs = cfg.Codecs
		}

		newFunc, ok := r.GetPluginNew(cfgNewEp.config().Plugin)
		if !ok {
			return Server{}, fmt.Errorf("%w: '%s', did you register it?", ErrUnknownEntrypoint, cfgNewEp.config().Plugin)
		}

		epLogger := logger.With("component", ComponentType, "plugin", cfgNewEp.config().Plugin, "entrypoint", epName)

		ep, err := newFunc(name, version, epName, cfgNewEp, epLogger, reg)
		if err != nil {
			return Server{}, err
		}

		if !ep.Enabled() {
			eps.Del(ep.Name())
			continue
		}

		eps.Set(ep.Name(), ep)
	}

	for epName, cfgEp := range cfg.Entrypoints {
		pFunc, ok := r.GetPlugin(cfgEp.Plugin)
		if !ok {
			return Server{}, fmt.Errorf("%w: '%s', did you register it?", ErrUnknownEntrypoint, cfgEp.Plugin)
		}

		epConfig, err := config.WalkMap(append([]string{DefaultConfigSection}, "entrypoints", epName), configData)
		if err != nil && !errors.Is(err, config.ErrNoSuchKey) {
			return Server{}, err
		}

		epLogger := logger.With("component", ComponentType, "plugin", cfgEp.Plugin, "entrypoint", epName)

		epOpts := []Option{WithEntrypointMiddlewares(mws...), WithEntrypointHandlers(handlers...)}
		if cfg.Codecs != nil {
			epOpts = append(epOpts, WithEntrypointCodecs(cfg.Codecs))
		}

		ep, err := pFunc(name, version, epName, epConfig, epLogger, reg, epOpts...)
		if err != nil {
			return Server{}, err
		}

		if !ep.Enabled() {
			eps.Del(ep.Name())
			continue
		}

		eps.Set(ep.Name(), ep)
	}

	srv := Server{
		entrypoints: eps,
	}

	return srv, nil
}

// Provide creates a new server using this Registry and registers it as a component.
func (r *Registry) Provide(
	svcCtx *cli.ServiceContextWithConfig,
	components *types.Components,
	logger log.Logger,
	reg registry.Type,
	opts ...ConfigOption,
) (Server, error) {
	srv, err := r.New(svcCtx.Name(), svcCtx.Version(), svcCtx.Config(), logger, reg, opts...)
	if err != nil {
		return Server{}, err
	}

	if components != nil {
		err = components.Add(&srv, types.PriorityServer)
		if err != nil {
			logger.Warn("while registering server as a component", "error", err)
		}
	}

	return srv, nil
}

// Start will start the HTTP servers on all entrypoints.
func (s *Server) Start(ctx context.Context) error {
	if s == nil || s.entrypoints == nil {
		return errors.New("failed to create server can't start")
	}

	var (
		gErr    error
		started []Entrypoint
	)

	s.entrypoints.Range(func(addr string, entrypoint Entrypoint) bool {
		err := entrypoint.Start(ctx)
		if err != nil {
			// Stop any already-started entrypoints before returning error to give them
			// a chance to free up resources, even if ctx was already canceled.
			stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Second*5)
			defer cancel()

			for _, ep := range started {
				_ = ep.Stop(stopCtx) //nolint:errcheck
			}

			gErr = multierror.Append(gErr, fmt.Errorf("start entrypoint (%s): %w", addr, err))

			return false
		}

		started = append(started, entrypoint)

		return true
	})

	return gErr
}

// Stop will stop the servers on all entrypoints and close the listeners.
func (s *Server) Stop(ctx context.Context) error {
	if s == nil || s.entrypoints == nil {
		return errors.New("failed to create server can't stop")
	}

	errChan := make(chan error, s.entrypoints.Len())

	var wg sync.WaitGroup

	// Stop all servers in parallel, they all share the deadline of ctx.
	s.entrypoints.Range(func(name string, e Entrypoint) bool {
		wg.Go(func() {
			nerr := e.Stop(ctx)
			if nerr != nil {
				errChan <- fmt.Errorf("stop entrypoint (%s): %w", name, nerr)
			}
		})

		return true
	})

	wg.Wait()
	close(errChan)

	var err error

	for nerr := range errChan {
		err = multierror.Append(err, nerr)
	}

	return err
}

// GetEntrypoints returns a map of entrypoints.
func (s *Server) GetEntrypoints() *container.Map[string, Entrypoint] {
	return s.entrypoints
}

// GetEntrypoint returns the requested entrypoint, if present.
func (s *Server) GetEntrypoint(name string) (Entrypoint, error) {
	if s == nil || s.entrypoints == nil {
		return nil, errors.New("requested entrypoint was not found")
	}

	e, ok := s.entrypoints.Get(name)
	if !ok {
		return nil, errors.New("requested entrypoint was not found")
	}

	return e, nil
}

// Type returns the orb component type.
func (s *Server) Type() string {
	return ComponentType
}

// String returns the component plugin name.
func (s *Server) String() string {
	return ComponentType
}
