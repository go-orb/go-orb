package server

import "github.com/go-orb/go-orb/codecs"

// DefaultConfigSection is the section key used in config files used to
// configure the server options.
var DefaultConfigSection = "server" //nolint:gochecknoglobals

// MiddlewareConfig is the base config for all middlewares.
type MiddlewareConfig struct {
	Plugin string `json:"plugin,omitempty" yaml:"plugin,omitempty"`
}

// EntrypointConfigType is here so we can do magic work on options.
type EntrypointConfigType interface {
	config() *EntrypointConfig
}

// Option is a functional entrypoint option.
type Option func(EntrypointConfigType)

var _ (EntrypointConfigType) = (*EntrypointConfig)(nil)

// EntrypointConfig is the base config for all entrypoints.
type EntrypointConfig struct {
	Plugin  string `json:"plugin"  yaml:"plugin"`
	Enabled bool   `json:"enabled" yaml:"enabled"`

	OptMiddlewares []Middleware       `json:"-" yaml:"-"`
	OptHandlers    []RegistrationFunc `json:"-" yaml:"-"`
	Codecs         codecs.Resolver    `json:"-" yaml:"-"`
}

// NewEntrypointConfig creates a new entrypoint config with the given opts.
func NewEntrypointConfig(opts ...Option) *EntrypointConfig {
	cfg := &EntrypointConfig{
		Enabled: true,
	}

	for _, option := range opts {
		option(cfg)
	}

	return cfg
}

func (e *EntrypointConfig) config() *EntrypointConfig {
	return e
}

// WithEntrypointPlugin sets the plugin of the entrypoint.
func WithEntrypointPlugin(p string) Option {
	return func(cfg EntrypointConfigType) {
		c := cfg.config()
		c.Plugin = p
	}
}

// WithEntrypointDisabled disables an entrypoint.
func WithEntrypointDisabled() Option {
	return func(cfg EntrypointConfigType) {
		c := cfg.config()
		c.Enabled = false
	}
}

// WithEntrypointMiddlewares appends the given middlewares.
func WithEntrypointMiddlewares(mws ...Middleware) Option {
	return func(cfg EntrypointConfigType) {
		c := cfg.config()
		c.OptMiddlewares = append(c.OptMiddlewares, mws...)
	}
}

// WithEntrypointHandlers appends the given handlers.
func WithEntrypointHandlers(hs ...RegistrationFunc) Option {
	return func(cfg EntrypointConfigType) {
		c := cfg.config()
		c.OptHandlers = append(c.OptHandlers, hs...)
	}
}

// WithEntrypointCodecs sets the codec resolver for the entrypoint.
func WithEntrypointCodecs(r codecs.Resolver) Option {
	return func(cfg EntrypointConfigType) {
		c := cfg.config()
		c.Codecs = r
	}
}

// Config is the global config for servers.
type Config struct {
	Middlewares []MiddlewareConfig          `json:"middlewares,omitempty" yaml:"middlewares,omitempty"`
	Handlers    []string                    `json:"handlers,omitempty"    yaml:"handlers,omitempty"`
	Entrypoints map[string]EntrypointConfig `json:"entrypoints,omitempty" yaml:"entrypoints,omitempty"`

	Codecs                codecs.Resolver                 `json:"-" yaml:"-"`
	functionalEntrypoints map[string]EntrypointConfigType `json:"-" yaml:"-"`
}

// NewConfig creates a new config struct with the given opts.
func NewConfig(opts ...ConfigOption) Config {
	cfg := Config{
		Entrypoints:           make(map[string]EntrypointConfig),
		functionalEntrypoints: make(map[string]EntrypointConfigType),
	}

	for _, option := range opts {
		option(&cfg)
	}

	return cfg
}

// ConfigOption allows to set options for MyConfig.
type ConfigOption func(*Config)

// WithEntrypointConfig allows you to create an entrypoint functionally.
func WithEntrypointConfig(epName string, config EntrypointConfigType) ConfigOption {
	return func(c *Config) {
		c.functionalEntrypoints[epName] = config
	}
}

// WithCodecs sets the codec resolver passed to entrypoints created by this server.
func WithCodecs(r codecs.Resolver) ConfigOption {
	return func(c *Config) {
		c.Codecs = r
	}
}
