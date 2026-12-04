package cli

import (
	"context"
	"os"
	"os/signal"
	"slices"
	"sync"
	"syscall"
)

// MainActionName is the name of the "main" action.
const MainActionName = "__main"

const configFlagName = "config"

func configureCommands(appContext *AppContext, commands []*Command, previousCommands []string) {
	for _, c := range commands {
		cmdPath := append(slices.Clip(previousCommands), c.Name)

		if !c.NoAction {
			c.InternalAction = func() error {
				appContext.SelectedCommand = slices.Clone(cmdPath)
				appContext.SelectedService = c.Service

				return nil
			}
		}

		if c.Subcommands != nil {
			configureCommands(appContext, c.Subcommands, cmdPath)
		}
	}
}

// AppContext holds app state of the main application for multiple services.
type AppContext struct {
	app        *App
	cancelFunc context.CancelFunc

	SelectedService string
	SelectedCommand []string

	Context       context.Context
	StopWaitGroup *sync.WaitGroup
}

// NewAppContext creates a new Application context.
func NewAppContext(app *App) *AppContext {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	appContext := &AppContext{
		app: app,

		Context:       ctx,
		cancelFunc:    cancel,
		StopWaitGroup: &sync.WaitGroup{},
	}

	if !app.NoAction {
		app.InternalAction = func() error {
			appContext.SelectedCommand = []string{MainActionName}
			appContext.SelectedService = app.Name

			return nil
		}
	}

	if !app.NoGlobalConfig {
		app.Flags = append(app.Flags, &Flag{
			Name:    configFlagName,
			Usage:   "Config file(s)",
			Default: []string{},
			EnvVars: []string{"CONFIG"},
		})
	}

	if app.Commands != nil {
		configureCommands(appContext, app.Commands, []string{})
	}

	return appContext
}

// App returns the application.
func (c *AppContext) App() *App {
	return c.app
}

// Name returns the name of the application.
func (c *AppContext) Name() string {
	return c.app.Name
}

// Version returns the version of the application.
func (c *AppContext) Version() string {
	return c.app.Version
}

// Close cancels the signal notification context without exiting the process.
func (c *AppContext) Close() {
	c.cancelFunc()
}

// ExitGracefully exits the application gracefully.
func (c *AppContext) ExitGracefully(exitCode int) {
	c.cancelFunc()
	c.StopWaitGroup.Wait()
	os.Exit(exitCode)
}

// ServiceContext holds the service state.
type ServiceContext struct {
	appContext *AppContext
	name       string
	version    string
}

// NewServiceContext creates a new Service context for the given service.
func NewServiceContext(appContext *AppContext, name string, version string) *ServiceContext {
	return &ServiceContext{
		appContext: appContext,
		name:       name,
		version:    version,
	}
}

// AppContext returns the underlying application context.
func (c *ServiceContext) AppContext() *AppContext {
	return c.appContext
}

// App returns the application.
func (c *ServiceContext) App() *App {
	return c.appContext.App()
}

// AppName returns the name of the application.
func (c *ServiceContext) AppName() string {
	return c.appContext.Name()
}

// AppVersion returns the version of the application.
func (c *ServiceContext) AppVersion() string {
	return c.appContext.Version()
}

// Context returns the context of the application.
func (c *ServiceContext) Context() context.Context {
	return c.appContext.Context
}

// StopWaitGroup returns the stop wait group of the application.
func (c *ServiceContext) StopWaitGroup() *sync.WaitGroup {
	return c.appContext.StopWaitGroup
}

// Name returns the name of the service.
func (c *ServiceContext) Name() string {
	return c.name
}

// Version returns the version of the service.
func (c *ServiceContext) Version() string {
	return c.version
}

// ExitAppGracefully exits the application gracefully.
func (c *ServiceContext) ExitAppGracefully(exitCode int) {
	c.appContext.ExitGracefully(exitCode)
}

// ServiceContextWithConfig is a ServiceContext with a config.
type ServiceContextWithConfig struct {
	*ServiceContext

	configData map[string]any
}

// NewServiceContextWithConfig creates a new Service context for the given service with config.
func NewServiceContextWithConfig(appContext *AppContext, name string, version string, configData map[string]any) *ServiceContextWithConfig {
	return &ServiceContextWithConfig{
		ServiceContext: NewServiceContext(appContext, name, version),
		configData:     configData,
	}
}

// Config returns the configuration of the service.
func (c *ServiceContextWithConfig) Config() map[string]any {
	return c.configData
}
