// Package log contains a slog compatible logger.
package log

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/go-orb/go-orb/cli"
	"github.com/go-orb/go-orb/config"
	"github.com/go-orb/go-orb/types"
)

// This is here to make sure Logger implements the component interface.
var _ types.Component = (*Logger)(nil)

// ComponentType is the name of the component type logger.
const ComponentType = "logger"

// Logger is a go-orb logger wrapping slog.Logger and implementing types.Component.
type Logger struct {
	*slog.Logger

	// config is the config used to create the current logger.
	config Config

	// pluginProvider is the provider of the current log handler.
	pluginProvider ProviderType

	// registry is the plugin registry that created this logger.
	registry *Registry

	// fields are all parameters passed to Logger.With.
	fields []any
}

// NewFromProvider creates a Logger directly from a started or unstarted Provider
// without requiring a log.Registry.
func NewFromProvider(cfg Config, provider ProviderType) (Logger, error) {
	err := provider.Start()
	if err != nil {
		return Logger{}, fmt.Errorf("while starting the log provider '%s': %w", provider.Key(), err)
	}

	return buildLogger(cfg, provider, nil)
}

func buildLogger(cfg Config, provider ProviderType, reg *Registry) (Logger, error) {
	handler, err := provider.Handler()
	if err != nil {
		return Logger{}, err
	}

	lvlHandler, err := NewLevelHandler(stringToSlogLevel(cfg.Level), handler)
	if err != nil {
		return Logger{}, err
	}

	fields := make([]any, 0, len(cfg.Fields))
	for k, v := range cfg.Fields {
		fields = append(fields, slog.Any(k, v))
	}

	logger := Logger{
		Logger:         slog.New(lvlHandler),
		pluginProvider: provider,
		registry:       reg,
		config:         cfg,
		fields:         fields,
	}

	if len(fields) > 0 {
		logger.Logger = logger.Logger.With(fields...)
	}

	if cfg.SetDefault {
		slog.SetDefault(logger.Logger)
	}

	return logger, nil
}

// New creates a new Logger from this registry using default config and opts.
func (r *Registry) New(opts ...Option) (Logger, error) {
	return r.NewConfigDatas([]string{}, nil, opts...)
}

// NewConfigDatas creates a new logger from this registry with the given configs and options.
func (r *Registry) NewConfigDatas(sections []string, configs map[string]any, opts ...Option) (Logger, error) {
	cfg := NewConfig(opts...)

	if configs == nil {
		data, err := config.ParseStruct(append(slices.Clip(sections), DefaultConfigSection), &cfg)
		if err != nil && !errors.Is(err, config.ErrNoSuchKey) {
			return Logger{}, fmt.Errorf("while creating a new config: %w", err)
		}

		configs = data
	} else {
		err := config.Parse(sections, DefaultConfigSection, configs, &cfg)
		if err != nil && !errors.Is(err, config.ErrNoSuchKey) {
			return Logger{}, fmt.Errorf("while creating a new config: %w", err)
		}
	}

	pf, ok := r.getPlugin(cfg.Plugin)
	if !ok {
		return Logger{}, fmt.Errorf("while getting the log plugin '%s'", cfg.Plugin)
	}

	provider, err := pf(sections, configs, opts...)
	if err != nil {
		return Logger{}, err
	}

	cachedProvider, err := r.getOrStartProvider(provider)
	if err != nil {
		return Logger{}, fmt.Errorf("while starting the log provider '%s': %w", provider.Key(), err)
	}

	return buildLogger(cfg, cachedProvider, r)
}

// Provide provides a new logger, sets it as slog's default logger, and registers it as a component.
func (r *Registry) Provide(
	svcCtx *cli.ServiceContextWithConfig,
	components *types.Components,
	opts ...Option,
) (Logger, error) {
	allOpts := make([]Option, 0, len(opts)+1)
	allOpts = append(allOpts, opts...)
	allOpts = append(allOpts, WithSetDefault())

	logger, err := r.NewConfigDatas([]string{}, svcCtx.Config(), allOpts...)
	if err != nil {
		return Logger{}, err
	}

	if components != nil {
		_ = components.Add(logger, types.PriorityLogger) //nolint:errcheck
	}

	return logger, nil
}

// ProvideWithServiceNameField provides a new logger with the service name field.
func (r *Registry) ProvideWithServiceNameField(
	svcCtx *cli.ServiceContextWithConfig,
	components *types.Components,
) (Logger, error) {
	return r.Provide(svcCtx, components, WithFields(map[string]any{"service": svcCtx.Name()}))
}

// WithLevel creates a copy of the logger with a new level.
// It will inherit all the fields and the context from the parent logger.
func (l Logger) WithLevel(level string) Logger {
	if level == "" {
		return l
	}

	cfg := l.config
	cfg.Level = level

	handler, err := l.pluginProvider.Handler()
	if err != nil {
		return l
	}

	lvlHandler, err := NewLevelHandler(stringToSlogLevel(level), handler)
	if err != nil {
		return l
	}

	fields := slices.Clip(l.fields)

	newLogger := Logger{
		Logger:         slog.New(lvlHandler),
		pluginProvider: l.pluginProvider,
		registry:       l.registry,
		config:         cfg,
		fields:         fields,
	}

	if len(fields) > 0 {
		newLogger.Logger = newLogger.Logger.With(fields...)
	}

	return newLogger
}

// WithConfig returns a new logger if there's a config for it in configs, else the current one.
// It adds the fields from the current logger.
func (l Logger) WithConfig(sections []string, configData map[string]any, opts ...Option) (Logger, error) {
	if !config.HasKey[map[string]any](sections, DefaultConfigSection, configData) {
		return l, nil
	}

	if l.registry == nil {
		cfg := l.config
		for _, o := range opts {
			o(&cfg)
		}

		err := config.Parse(sections, DefaultConfigSection, configData, &cfg)
		if err != nil && !errors.Is(err, config.ErrNoSuchKey) {
			return Logger{}, err
		}

		return l.WithLevel(cfg.Level), nil
	}

	newLogger, err := l.registry.NewConfigDatas(sections, configData, opts...)
	if err != nil {
		return Logger{}, err
	}

	return newLogger.With(l.fields...), nil
}

// WithOpts returns a new logger with the given opts.
// It adds the fields from the current logger.
func (l Logger) WithOpts(opts ...Option) (Logger, error) {
	if l.registry == nil {
		cfg := l.config
		for _, o := range opts {
			o(&cfg)
		}

		return l.WithLevel(cfg.Level), nil
	}

	nl, err := l.registry.New(opts...)
	if err != nil {
		return Logger{}, err
	}

	return nl.With(l.fields...), nil
}

// With returns a new Logger that includes the given arguments, converted to
// Attrs as in [Logger.Log].
func (l Logger) With(args ...any) Logger {
	l.fields = append(slices.Clip(l.fields), args...)
	l.Logger = l.Logger.With(args...)

	return l
}

// Start no-op.
func (l Logger) Start(_ context.Context) error {
	return nil
}

// Stop stops all cached plugins if this is the default logger (or stops its own provider
// when constructed directly without a registry).
func (l Logger) Stop(ctx context.Context) error {
	if !l.config.SetDefault {
		return nil
	}

	if l.registry != nil {
		l.registry.stopAll(ctx)
		return nil
	}

	if l.pluginProvider.Provider != nil {
		return l.pluginProvider.Stop(ctx)
	}

	return nil
}

// String returns current handler plugin used.
func (l Logger) String() string {
	return l.config.Plugin
}

// Type returns the component type.
func (l Logger) Type() string {
	return ComponentType
}

// Level returns the level as slog.Level.
func (l Logger) Level() slog.Level {
	return stringToSlogLevel(l.config.Level)
}

// Trace logs at TraceLevel.
func (l Logger) Trace(msg string, args ...any) {
	l.Log(context.Background(), LevelTrace, msg, args...)
}

// TraceContext logs with context.Context.
func (l Logger) TraceContext(ctx context.Context, msg string, args ...any) {
	l.Log(ctx, LevelTrace, msg, args...)
}
