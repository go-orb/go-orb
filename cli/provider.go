package cli

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"slices"

	"github.com/go-orb/go-orb/config"
	"github.com/go-orb/go-orb/types"
	"github.com/go-orb/go-orb/util/slicemap"
)

func flagToMap(globalSections []string, flag *Flag, cliResult map[string]any) {
	for _, cp := range flag.ConfigPaths {
		if len(cp) == 0 {
			continue
		}

		sections := append(slices.Clip(globalSections), cp[:len(cp)-1]...)

		data := cliResult
		for _, s := range sections {
			if tmp, ok := data[s].(map[string]any); ok && tmp != nil {
				data = tmp
			} else {
				tmp := map[string]any{}
				data[s] = tmp
				data = tmp
			}
		}

		data[cp[len(cp)-1]] = flag.Value
	}
}

// AppConfigData is the config data type.
type AppConfigData map[string]any

// ParseApp parses CLI flags from args and loads app-level hardcoded/URL configs.
// Used by multi-service apps before dispatching to a specific service.
func ParseApp(
	appContext *AppContext,
	parser ParserFunc,
	loader *config.Loader,
	args []string,
) (AppConfigData, []*Flag, error) {
	flags, err := parser(appContext, args)
	if err != nil {
		return nil, nil, err
	}

	appCfg, err := LoadAppConfig(appContext, loader)
	if err != nil {
		return nil, nil, err
	}

	return appCfg, flags, nil
}

// LoadAppConfig loads hardcoded configs and config URLs defined on appContext.App().
func LoadAppConfig(appContext *AppContext, loader *config.Loader) (AppConfigData, error) {
	cfg := map[string]any{}

	err := loadHardcodedConfigs(appContext, loader, cfg)
	if err != nil {
		return AppConfigData{}, err
	}

	err = loadHardcodedConfigURLs(appContext, loader, cfg)
	if err != nil {
		return AppConfigData{}, err
	}

	return AppConfigData(cfg), nil
}

// LoadService builds a ServiceContextWithConfig for a named service from
// already-parsed app config and CLI flags.
func LoadService(
	appContext *AppContext,
	name string,
	version string,
	loader *config.Loader,
	appConfigData AppConfigData,
	flags []*Flag,
) (*ServiceContextWithConfig, error) {
	serviceContext := NewServiceContext(appContext, name, version)

	result := slicemap.CopyMap(appConfigData)
	if result == nil {
		result = map[string]any{}
	}

	// Process command-line flags.
	cfg, err := processFlags(serviceContext, loader, flags)
	if err != nil {
		return nil, err
	}

	err = config.Merge(&result, cfg)
	if err != nil {
		return nil, err
	}

	// If multi-service config is enabled, walk the map to get the service-specific config.
	if !serviceContext.App().NoMultiServiceConfig {
		result, err = config.WalkMap(types.SplitServiceName(serviceContext.Name()), result)
		if err != nil && !errors.Is(err, config.ErrNoSuchKey) {
			return nil, err
		}
	}

	return NewServiceContextWithConfig(serviceContext.appContext, serviceContext.name, serviceContext.version, result), nil
}

// LoadSingleService parses flags, loads app config, and returns the
// ServiceContextWithConfig for a single-service application.
func LoadSingleService(
	appContext *AppContext,
	parser ParserFunc,
	loader *config.Loader,
	args []string,
) (*ServiceContextWithConfig, error) {
	appCfg, flags, err := ParseApp(appContext, parser, loader, args)
	if err != nil {
		return nil, err
	}

	return LoadService(appContext, appContext.Name(), appContext.Version(), loader, appCfg, flags)
}

// loadHardcodedConfigs loads configs from memory strings (app.HardcodedConfigs).
func loadHardcodedConfigs(appContext *AppContext, loader *config.Loader, into map[string]any) error {
	app := appContext.App()
	if app.HardcodedConfigs == nil {
		return nil
	}

	for i, configData := range app.HardcodedConfigs {
		b64 := base64.URLEncoding.EncodeToString([]byte(configData.Data))
		urlString := fmt.Sprintf("file:///memory%d.%s?base64=%s", i, configData.Format, b64)

		cfg, err := loadConfigFromURL(loader, urlString)
		if err != nil {
			return err
		}

		err = config.Merge(&into, cfg)
		if err != nil {
			return err
		}
	}

	return nil
}

// loadHardcodedConfigURLs loads configs from URL strings (app.HardcodedConfigURLs).
func loadHardcodedConfigURLs(appContext *AppContext, loader *config.Loader, into map[string]any) error {
	app := appContext.App()
	if app.HardcodedConfigURLs == nil {
		return nil
	}

	for _, urlString := range app.HardcodedConfigURLs {
		cfg, err := loadConfigFromURL(loader, urlString)
		if err != nil {
			return err
		}

		err = config.Merge(&into, cfg)
		if err != nil {
			return err
		}
	}

	return nil
}

// loadConfigFromURL loads config from a single URL string.
func loadConfigFromURL(loader *config.Loader, urlString string) (map[string]any, error) {
	u, err := url.Parse(urlString)
	if err != nil {
		return nil, fmt.Errorf("invalid URL %s: %w", urlString, err)
	}

	cfg, err := loader.Read(u)
	if err != nil {
		return nil, fmt.Errorf("failed to read config from %s: %w", urlString, err)
	}

	return cfg, nil
}

// processFlags processes CLI flags and loads any config files specified.
func processFlags(serviceContext *ServiceContext, loader *config.Loader, flags []*Flag) (map[string]any, error) {
	cliData := map[string]any{}

	// First pass: load any --config files so regular CLI flags can override them.
	for _, flag := range flags {
		if flag.Name != configFlagName {
			continue
		}

		urls, ok := flag.Value.([]string)
		if !ok {
			continue // Skip if not a []string (user redefined config flag).
		}

		for _, urlString := range urls {
			cfg, err := loadConfigFromURL(loader, urlString)
			if err != nil {
				return nil, err
			}

			err = config.Merge(&cliData, cfg)
			if err != nil {
				return nil, err
			}
		}
	}

	// Second pass: apply regular CLI flags on top of loaded config files.
	for _, flag := range flags {
		if flag.Name == configFlagName {
			continue
		}

		if !serviceContext.App().NoMultiServiceConfig {
			flagToMap(types.SplitServiceName(serviceContext.Name()), flag, cliData)
		} else {
			flagToMap(nil, flag, cliData)
		}
	}

	return cliData, nil
}
