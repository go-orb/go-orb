package config_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/go-orb/go-orb/config"
)

const (
	sectionCom = "com"
	levelDebug = "DEBUG"
	keyLevel   = "level"
	keyList    = "list"
	keyName    = "name"

	sectionExample = "example"
	pluginSlog     = "slog"
	sectionLogger  = "logger"
)

type logConfig struct {
	Plugin string `json:"plugin,omitempty"`
	Level  string `json:"level,omitempty"`
}

// ParseStruct walked down into the sections it created but returned the
// innermost map, so the nesting was silently dropped.
func TestParseStructKeepsSections(t *testing.T) {
	cfg := logConfig{Plugin: pluginSlog, Level: levelDebug}

	data, err := config.ParseStruct([]string{sectionCom, sectionExample, sectionLogger}, &cfg)
	if err != nil {
		t.Fatalf("parse struct: %v", err)
	}

	section, err := config.WalkMap([]string{sectionCom, sectionExample}, data)
	if err != nil {
		t.Fatalf("walk map: %v", err)
	}

	if _, ok := section[sectionLogger]; !ok {
		t.Fatalf("the 'logger' section is missing, got: %+v", data)
	}

	// And it must round-trip back into a struct.
	got := logConfig{}

	err = config.Parse([]string{sectionCom, sectionExample}, sectionLogger, data, &got)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	if got != cfg {
		t.Errorf("got: %+v, want: %+v", got, cfg)
	}
}

func TestParseStructWithoutSections(t *testing.T) {
	cfg := logConfig{Plugin: pluginSlog, Level: levelDebug}

	data, err := config.ParseStruct([]string{}, &cfg)
	if err != nil {
		t.Fatalf("parse struct: %v", err)
	}

	if got, want := data["plugin"], pluginSlog; got != want {
		t.Errorf("got: %v, want: %v", got, want)
	}
}

func TestWalkMap(t *testing.T) {
	data := map[string]any{
		sectionCom: map[string]any{
			sectionExample: map[string]any{
				sectionLogger: map[string]any{keyLevel: levelDebug},
			},
			keyList: []any{
				map[string]any{keyName: "first"},
				map[string]any{keyName: "second"},
			},
		},
	}

	got, err := config.WalkMap([]string{sectionCom, sectionExample, sectionLogger}, data)
	if err != nil {
		t.Fatalf("walk map: %v", err)
	}

	if want := (map[string]any{keyLevel: levelDebug}); !reflect.DeepEqual(got, want) {
		t.Errorf("got: %+v, want: %+v", got, want)
	}

	// A numeric section indexes into a slice.
	got, err = config.WalkMap([]string{sectionCom, keyList, "1"}, data)
	if err != nil {
		t.Fatalf("walk map: %v", err)
	}

	if want := (map[string]any{keyName: "second"}); !reflect.DeepEqual(got, want) {
		t.Errorf("got: %+v, want: %+v", got, want)
	}

	// Out of range and unknown keys are ErrNoSuchKey, callers rely on that.
	_, err = config.WalkMap([]string{sectionCom, keyList, "9"}, data)
	if !errors.Is(err, config.ErrNoSuchKey) {
		t.Errorf("got: %v, want: %v", err, config.ErrNoSuchKey)
	}

	_, err = config.WalkMap([]string{sectionCom, "nope"}, data)
	if !errors.Is(err, config.ErrNoSuchKey) {
		t.Errorf("got: %v, want: %v", err, config.ErrNoSuchKey)
	}
}

func TestSingleGet(t *testing.T) {
	data := map[string]any{
		"string": "value",
		"number": float64(42),
		"slice":  []any{"a", "b"},
		"map":    map[string]any{"k": "v"},
	}

	gotString, err := config.SingleGet(data, "string", "")
	if err != nil || gotString != "value" {
		t.Errorf("got: %v/%v, want: value/nil", gotString, err)
	}

	gotNumber, err := config.SingleGet(data, "number", float64(0))
	if err != nil || gotNumber != 42 {
		t.Errorf("got: %v/%v, want: 42/nil", gotNumber, err)
	}

	gotSlice, err := config.SingleGet(data, "slice", []string{})
	if err != nil || !reflect.DeepEqual(gotSlice, []string{"a", "b"}) {
		t.Errorf("got: %v/%v, want: [a b]/nil", gotSlice, err)
	}

	// A missing key returns the default and ErrNoSuchKey.
	got, err := config.SingleGet(data, "nope", "fallback")
	if !errors.Is(err, config.ErrNoSuchKey) || got != "fallback" {
		t.Errorf("got: %v/%v, want: fallback/%v", got, err, config.ErrNoSuchKey)
	}

	// Wrong type returns the default and ErrTypesDontMatch.
	_, err = config.SingleGet(data, "string", map[string]any{})
	if !errors.Is(err, config.ErrTypesDontMatch) {
		t.Errorf("got: %v, want: %v", err, config.ErrTypesDontMatch)
	}
}

func TestHasKey(t *testing.T) {
	data := map[string]any{sectionCom: map[string]any{sectionLogger: map[string]any{keyLevel: levelDebug}}}

	if !config.HasKey[map[string]any]([]string{sectionCom}, sectionLogger, data) {
		t.Error("'com.logger' should exist")
	}

	if config.HasKey[map[string]any]([]string{sectionCom}, "client", data) {
		t.Error("'com.client' should not exist")
	}
}

func TestSingleGetStringSliceAndWalkMapEdgeCases(t *testing.T) {
	data := map[string]any{
		"typed":  []string{"x", "y"},
		"list":   []any{map[string]any{"k": "v"}},
		"nested": map[string]any{"k": "v"},
	}

	got, err := config.SingleGet(data, "typed", []string{})
	if err != nil || !reflect.DeepEqual(got, []string{"x", "y"}) {
		t.Fatalf("SingleGet([]string) = %v, %v; want [x y], nil", got, err)
	}

	// Empty section segment must yield ErrNoSuchKey, not a strconv parse error.
	_, err = config.WalkMap([]string{"nested", ""}, data)
	if !errors.Is(err, config.ErrNoSuchKey) {
		t.Fatalf("WalkMap with empty segment err = %v, want ErrNoSuchKey", err)
	}

	// Out-of-range numeric index must return an empty map, not the parent map.
	res, err := config.WalkMap([]string{"list", "5"}, data)
	if !errors.Is(err, config.ErrNoSuchKey) {
		t.Fatalf("WalkMap out-of-range err = %v, want ErrNoSuchKey", err)
	}

	if len(res) != 0 {
		t.Fatalf("WalkMap out-of-range returned non-empty map: %+v", res)
	}

	// Loader.Read(nil) must not panic.
	loader := config.NewLoader(nil)

	_, err = loader.Read(nil)
	if !errors.Is(err, config.ErrUnknownScheme) {
		t.Fatalf("Read(nil) err = %v, want ErrUnknownScheme", err)
	}
}

func TestURLAndDurationJSON(t *testing.T) {
	u, err := config.NewURL("https://example.com/path?a=1&b=2")
	if err != nil {
		t.Fatalf("NewURL: %v", err)
	}

	type holder struct {
		U   config.URL      `json:"u"`
		Nil config.URL      `json:"nil"`
		D   config.Duration `json:"d"`
	}

	raw, err := json.Marshal(holder{U: *u})
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}

	var decoded holder

	err = json.Unmarshal(raw, &decoded)
	if err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}

	if decoded.U.String() != "https://example.com/path?a=1&b=2" {
		t.Fatalf("URL round-trip corrupted: got %q", decoded.U.String())
	}

	if decoded.Nil.URL != nil {
		t.Fatalf("expected nil URL after null round-trip, got %v", decoded.Nil.URL)
	}

	err = json.Unmarshal([]byte(`{"u":null,"d":null}`), &decoded)
	if err != nil {
		t.Fatalf("unmarshaling null URL/Duration failed: %v", err)
	}

	if decoded.U.URL != nil {
		t.Fatalf("expected nil URL after explicit null, got %v", decoded.U.URL)
	}
}
