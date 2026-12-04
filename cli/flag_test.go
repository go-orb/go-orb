package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const sectionRegistry = "registry"

func TestStringFlag(t *testing.T) {
	flag := NewFlag(
		"string",
		"",
		FlagConfigPaths([]string{sectionRegistry, "string"}),
		FlagUsage("demo String flag"),
	)

	// Initial value of flag must be nil
	require.Nil(t, flag.Value)

	flag.Value = int64(0)
	_, err := FlagValue[string](flag)
	require.Error(t, err)

	flag.Value = "somevalue"
	v, err := FlagValue[string](flag)
	require.NoError(t, err)
	assert.Equal(t, "somevalue", v)
}

func TestIntFlag(t *testing.T) {
	flag := NewFlag(
		"int",
		300,
		FlagConfigPaths([]string{sectionRegistry, "int"}),
		FlagUsage("demo Int flag"),
	)

	// Initial value of flag must be nil
	require.Nil(t, flag.Value)

	flag.Value = ""
	_, err := FlagValue[int](flag)
	require.Error(t, err)

	flag.Value = 10
	v, err := FlagValue[int](flag)
	require.NoError(t, err)
	assert.Equal(t, 10, v)
}

func TestStringSliceFlag(t *testing.T) {
	flag := NewFlag(
		"stringslice",
		[]string{"1", "2"},
		FlagConfigPaths([]string{sectionRegistry, "stringslice"}),
		FlagUsage("demo StringSlice flag"),
	)

	// Initial value of flag must be nil
	require.Nil(t, flag.Value)

	flag.Value = ""
	_, err := FlagValue[[]string](flag)
	require.Error(t, err)

	flag.Value = []string{"a", "b"}
	v, err := FlagValue[[]string](flag)
	require.NoError(t, err)
	assert.Equal(t, []string{"a", "b"}, v)
}
