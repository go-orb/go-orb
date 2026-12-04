// Package orb provides component lifecycle helpers for go-orb applications.
package orb

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/go-orb/go-orb/log"
	"github.com/go-orb/go-orb/types"
)

// DefaultStopTimeout is the default timeout applied when stopping components
// during rollback or shutdown in Start and Run.
//
//nolint:gochecknoglobals
var DefaultStopTimeout = 10 * time.Second

// Start starts all components in priority order. If any component fails to start,
// all previously started components are stopped in reverse order before returning
// the error.
func Start(ctx context.Context, components *types.Components, logger log.Logger) error {
	if components == nil {
		return nil
	}

	var started []types.Component

	for _, comp := range components.Iterate(false) {
		name := fmt.Sprintf("%s/%s", comp.Type(), comp.String())
		logger.Debug("Starting", "component", name)

		err := comp.Start(ctx)
		if err != nil {
			logger.Error("Failed to start", "error", err, "component", name)

			stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), DefaultStopTimeout)

			for _, sComp := range slices.Backward(started) {
				sName := fmt.Sprintf("%s/%s", sComp.Type(), sComp.String())
				logger.Debug("Stopping", "component", sName)

				stopErr := sComp.Stop(stopCtx)
				if stopErr != nil {
					logger.Error("Failed to stop", "error", stopErr, "component", sName)
				}
			}

			cancel()

			return fmt.Errorf("failed to start component %s: %w", name, err)
		}

		started = append(started, comp)
	}

	return nil
}

// Stop stops all components in reverse priority order, logging and joining any errors.
func Stop(ctx context.Context, components *types.Components, logger log.Logger) error {
	if components == nil {
		return nil
	}

	var errs []error

	for _, comp := range components.Iterate(true) {
		name := fmt.Sprintf("%s/%s", comp.Type(), comp.String())
		logger.Debug("Stopping", "component", name)

		err := comp.Stop(ctx)
		if err != nil {
			logger.Error("Failed to stop", "error", err, "component", name)
			errs = append(errs, fmt.Errorf("failed to stop component %s: %w", name, err))
		}
	}

	return errors.Join(errs...)
}

// Run starts all components, invokes fn (or waits for ctx.Done() if fn is nil),
// and stops all components in reverse order before returning.
func Run(
	ctx context.Context,
	components *types.Components,
	logger log.Logger,
	fn func(context.Context) error,
) error {
	err := Start(ctx, components, logger)
	if err != nil {
		return err
	}

	var runErr error
	if fn != nil {
		runErr = fn(ctx)
	} else {
		<-ctx.Done()
	}

	stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), DefaultStopTimeout)
	defer cancel()

	stopErr := Stop(stopCtx, components, logger)

	return errors.Join(runErr, stopErr)
}
