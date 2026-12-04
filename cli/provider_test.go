package cli

import (
	"net/url"
	"testing"

	"github.com/go-orb/go-orb/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	cmdRoot       = "root"
	cmdMid        = "mid"
	sectionLogger = "logger"
	keyLevel      = "level"
)

type fakeConfigSource struct {
	data map[string]any
}

func (f fakeConfigSource) String() string    { return "fake" }
func (f fakeConfigSource) Schemes() []string { return []string{"testcfg"} }
func (f fakeConfigSource) Read(_ *url.URL) (map[string]any, error) {
	return f.data, nil
}

func TestConfigureCommandsNoSiblingCorruption(t *testing.T) {
	sub1 := &Command{Name: "sub1", Service: "svc1"}
	sub2 := &Command{Name: "sub2", Service: "svc2"}
	leaf1 := &Command{Name: "leaf1", Service: "svc1"}
	leaf2 := &Command{Name: "leaf2", Service: "svc2"}
	branch1 := &Command{Name: "branch1", Subcommands: []*Command{leaf1}}
	branch2 := &Command{Name: "branch2", Subcommands: []*Command{leaf2}}
	mid := &Command{Name: cmdMid, Subcommands: []*Command{branch1, branch2}}
	root := &Command{Name: cmdRoot, Subcommands: []*Command{mid, sub1, sub2}}

	app := &App{
		Name:           "testapp",
		NoGlobalConfig: true,
		Commands:       []*Command{root},
	}

	appCtx := NewAppContext(app)
	defer appCtx.cancelFunc()

	require.NoError(t, leaf1.InternalAction())
	assert.Equal(t, []string{cmdRoot, cmdMid, "branch1", "leaf1"}, appCtx.SelectedCommand)

	require.NoError(t, leaf2.InternalAction())
	assert.Equal(t, []string{cmdRoot, cmdMid, "branch2", "leaf2"}, appCtx.SelectedCommand)
}

func TestFlagToMapEdgeCases(t *testing.T) {
	// Empty config path must not panic; non-map intermediate should be replaced in place.
	result := map[string]any{
		"section": "scalar-not-map",
	}

	flag := &Flag{
		Name:        "opt",
		Value:       "val",
		ConfigPaths: [][]string{{}, {"section", "key"}},
	}

	flagToMap(nil, flag, result)

	sec, ok := result["section"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "val", sec["key"])
	assert.NotContains(t, result, "key")
}

func TestProvideServiceConfigDataIsolationAndPrecedence(t *testing.T) {
	loader := config.NewLoader(nil, fakeConfigSource{
		data: map[string]any{
			sectionLogger: map[string]any{
				keyLevel: "INFO",
			},
		},
	})

	app := &App{
		Name:                 "testapp",
		NoGlobalConfig:       true,
		NoMultiServiceConfig: true,
	}

	appCtx := NewAppContext(app)
	defer appCtx.Close()

	appData := AppConfigData{
		sectionLogger: map[string]any{
			keyLevel: "WARN",
		},
	}

	// Regular flag appears BEFORE --config flag, yet CLI flag must still win.
	flags := []*Flag{
		{
			Name:        "log-level",
			Value:       "DEBUG",
			ConfigPaths: [][]string{{sectionLogger, keyLevel}},
		},
		{
			Name:  configFlagName,
			Value: []string{"testcfg://mem"},
		},
	}

	svcCfg, err := LoadService(appCtx, "svc1", "v1", loader, appData, flags)
	require.NoError(t, err)

	loggerCfg, ok := svcCfg.Config()[sectionLogger].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "DEBUG", loggerCfg[keyLevel])

	// Shared appData must not have been mutated.
	origLogger, ok := appData[sectionLogger].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "WARN", origLogger[keyLevel])
}
