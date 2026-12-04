// Package config provides config handling for go-orb.
package config

import (
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strconv"

	"dario.cat/mergo"
	"github.com/go-orb/go-orb/codecs"
	"github.com/go-orb/go-orb/config/source"
)

func isNumeric(s string) bool {
	if s == "" {
		return false
	}

	for _, v := range s {
		if v < '0' || v > '9' {
			return false
		}
	}

	return true
}

// WalkMap walks into the sections and returns the map[string]any of that section.
//
// If a section is a slice, the next section should be a number.
//
// Example:
//
//	config := map[string]any{
//	    "foo": map[string]any{
//	        "bar": map[string]any{
//	            "baz": "value",
//	        },
//	    },
//	}
//
// WalkMap([]string{"foo", "bar"}, config) returns map[string]any{"baz": "value"}.
func WalkMap(sections []string, in map[string]any) (map[string]any, error) {
	data := in

	for i := 0; i < len(sections); i++ {
		section := sections[i]

		if i+1 < len(sections) && isNumeric(sections[i+1]) {
			snum, err := strconv.ParseInt(sections[i+1], 10, 64)
			if err != nil {
				return map[string]any{}, fmt.Errorf("while parsing the section number: %w", err)
			}

			sliceData, err := SingleGet(data, section, []any{})
			if err != nil {
				return map[string]any{}, fmt.Errorf("while walking sections '%s': %w", sections, err)
			}

			if int64(len(sliceData)) <= snum {
				return map[string]any{}, fmt.Errorf("while walking sections '%s': %w", sections, ErrNoSuchKey)
			}

			tmpData, ok := sliceData[snum].(map[string]any)
			if !ok {
				return map[string]any{}, fmt.Errorf("while walking sections '%s': %w", sections, ErrNoSuchKey)
			}

			data = tmpData
			i++

			continue
		}

		var err error

		data, err = SingleGet(data, section, map[string]any{})
		if err != nil {
			return data, fmt.Errorf("while walking sections '%s': %w", sections, err)
		}
	}

	return data, nil
}

// Loader reads and dumps config data using explicit sources and a codec resolver.
type Loader struct {
	codecs  codecs.Resolver
	sources []source.Source
}

// NewLoader creates a new Loader with the given codec resolver and config sources.
func NewLoader(codecResolver codecs.Resolver, sources ...source.Source) *Loader {
	return &Loader{
		codecs:  codecResolver,
		sources: slices.Clone(sources),
	}
}

// Read reads u into map[string]any using the first source matching u.Scheme.
func (l *Loader) Read(u *url.URL) (map[string]any, error) {
	if l == nil || u == nil {
		return nil, ErrUnknownScheme
	}

	for _, cs := range l.sources {
		if slices.Contains(cs.Schemes(), u.Scheme) {
			return cs.Read(u)
		}
	}

	return nil, ErrUnknownScheme
}

// Dump serializes cfg using the codec matching codecMime from the loader's codec resolver.
func (l *Loader) Dump(codecMime string, cfg map[string]any) ([]byte, error) {
	if l == nil {
		return Dump(nil, codecMime, cfg)
	}

	return Dump(l.codecs, codecMime, cfg)
}

// Parse parses the config map into the given struct.
// Param target should be a pointer to the config to parse into.
func Parse[TMap any](sections []string, key string, config map[string]any, target TMap) error {
	if config == nil {
		return nil
	}

	var (
		data map[string]any
		err  error
	)

	if len(sections) > 0 {
		data, err = WalkMap(sections, config)
		if err != nil {
			return err
		}
	} else {
		data = config
	}

	if key != "" {
		data, err = SingleGet(data, key, map[string]any{})
		if err != nil {
			return err
		}
	}

	b, err := json.Marshal(data)
	if err != nil {
		return err
	}

	return json.Unmarshal(b, target)
}

// ParseSlice parses a slice from the config map into the given target slice pointer.
func ParseSlice[TSlice any](sections []string, key string, config map[string]any, target TSlice) error {
	if config == nil {
		return nil
	}

	var (
		data map[string]any
		err  error
	)

	if len(sections) > 0 {
		data, err = WalkMap(sections, config)
		if err != nil {
			return err
		}
	} else {
		data = config
	}

	val, ok := data[key]
	if !ok {
		return ErrNoSuchKey
	}

	if val == nil {
		return nil
	}

	b, err := json.Marshal(val)
	if err != nil {
		return err
	}

	return json.Unmarshal(b, target)
}

// Merge merges the given source into the destination.
func Merge[T any](dst *T, src T) error {
	return mergo.Merge(dst, src, mergo.WithOverride)
}

// Dump is a helper function to dump config to []byte using the given codec resolver.
func Dump(codecResolver codecs.Resolver, codecMime string, config map[string]any) ([]byte, error) {
	if codecResolver == nil {
		return nil, fmt.Errorf("%w for %s, no codec registry configured", codecs.ErrUnknownMimeType, codecMime)
	}

	codec, err := codecResolver.GetMime(codecMime)
	if err != nil {
		return nil, err
	}

	return codec.Marshal(config)
}

// HasKey returns a boolean which indicates if the given sections and key exist in the configs.
func HasKey[T any](sections []string, key string, config map[string]any) bool {
	var tmp T

	// Walk into the sections.
	data, err := WalkMap(sections, config)
	if err != nil {
		return false
	}

	_, err = SingleGet(data, key, tmp)

	return err == nil
}

// ParseStruct is a helper to make any struct with `json` tags a map[string]any with sections.
//
// The returned map is the root of the section tree, `toParse` ends up in the
// innermost section.
//
// Example:
//
//	ParseStruct([]string{"foo", "bar"}, cfg) returns
//	map[string]any{"foo": map[string]any{"bar": <cfg as map>}}
func ParseStruct[TParse any](sections []string, toParse TParse) (map[string]any, error) {
	root := map[string]any{}

	// Walk down into the sections, creating them as needed, `data` ends up
	// being the innermost section while `root` stays the map we return.
	data := root

	for _, s := range sections {
		if tmp, ok := data[s].(map[string]any); ok {
			data = tmp
			continue
		}

		tmp := map[string]any{}
		data[s] = tmp
		data = tmp
	}

	b, err := json.Marshal(toParse)
	if err != nil {
		return nil, fmt.Errorf("encoding: %w", err)
	}

	err = json.Unmarshal(b, &data)
	if err != nil {
		return nil, fmt.Errorf("decoding: %w", err)
	}

	// Decoding into a map may have replaced the map `data` points at, so link
	// the result back into its parent section.
	if len(sections) > 0 {
		parent := root
		for _, s := range sections[:len(sections)-1] {
			//nolint:errcheck // Created by the loop above.
			parent = parent[s].(map[string]any)
		}

		parent[sections[len(sections)-1]] = data
	} else {
		root = data
	}

	return root, nil
}
