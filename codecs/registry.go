package codecs

import (
	"fmt"
	"maps"
	"strings"
	"sync"
)

// Resolver is the read-only interface for looking up codecs by name, MIME type,
// or file extension.
type Resolver interface {
	Get(name string) (Marshaler, bool)
	GetMime(mime string) (Marshaler, error)
	GetExt(ext string) (Marshaler, error)
	GetEncoder(mime string, v any) (Marshaler, error)
	GetDecoder(mime string, v any) (Marshaler, error)
	Range(fn func(name string, codec Marshaler) bool)
}

var _ Resolver = (*Registry)(nil)

// Registry is an instance-scoped, thread-safe registry of codecs.
type Registry struct {
	mu      sync.RWMutex
	plugins map[string]Marshaler
	mimeMap map[string]Marshaler
	extMap  map[string]Marshaler
}

// NewRegistry creates a new codec registry pre-populated with the given marshalers.
func NewRegistry(marshalers ...Marshaler) *Registry {
	reg := &Registry{
		plugins: make(map[string]Marshaler, len(marshalers)),
		mimeMap: make(map[string]Marshaler),
		extMap:  make(map[string]Marshaler),
	}

	for _, marshaler := range marshalers {
		if marshaler == nil {
			continue
		}

		reg.Register(marshaler.Name(), marshaler)
	}

	return reg
}

// Register makes a codec available by the provided name, its MIME types, and its
// file extensions. It returns false if a codec with that name has already been
// registered, in which case the first registration is kept.
func (r *Registry) Register(name string, codec Marshaler) bool {
	if r == nil || codec == nil {
		return false
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.plugins[name]; exists {
		return false
	}

	r.plugins[name] = codec

	for _, mime := range codec.ContentTypes() {
		normalized := filterMime(mime)
		if _, exists := r.mimeMap[normalized]; !exists {
			r.mimeMap[normalized] = codec
		}
	}

	for _, ext := range codec.Exts() {
		if _, exists := r.extMap[ext]; !exists {
			r.extMap[ext] = codec
		}
	}

	return true
}

// Get returns a codec registered under the given plugin name.
func (r *Registry) Get(name string) (Marshaler, bool) {
	if r == nil {
		return nil, false
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	codec, ok := r.plugins[name]

	return codec, ok
}

// Range calls fn sequentially for each registered codec. If fn returns false,
// iteration stops.
func (r *Registry) Range(fn func(name string, codec Marshaler) bool) {
	if r == nil {
		return
	}

	r.mu.RLock()

	snapshot := make(map[string]Marshaler, len(r.plugins))
	maps.Copy(snapshot, r.plugins)

	r.mu.RUnlock()

	for k, v := range snapshot {
		if !fn(k, v) {
			return
		}
	}
}

// filterMime normalizes case, trims whitespace, and strips MIME parameters.
func filterMime(mime string) string {
	mime = strings.ToLower(strings.TrimSpace(mime))

	for i, char := range mime {
		if char == ' ' || char == ';' {
			return mime[:i]
		}
	}

	return mime
}

// GetMime returns a codec for a mime type.
func (r *Registry) GetMime(mime string) (Marshaler, error) {
	if r == nil {
		return nil, fmt.Errorf("%w for %s, no codec registry configured", ErrUnknownMimeType, mime)
	}

	r.mu.RLock()
	codec, ok := r.mimeMap[filterMime(mime)]
	r.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("%w for %s, did you register the codec?", ErrUnknownMimeType, mime)
	}

	return codec, nil
}

// GetExt returns a codec for a file extension.
func (r *Registry) GetExt(ext string) (Marshaler, error) {
	if r == nil {
		return nil, fmt.Errorf("%w for %s, no codec registry configured", ErrUnknownExt, ext)
	}

	r.mu.RLock()
	codec, ok := r.extMap[ext]
	r.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("%w for %s, did you register the codec?", ErrUnknownExt, ext)
	}

	return codec, nil
}

// GetEncoder returns an encoder codec for a mime and Go type.
func (r *Registry) GetEncoder(mime string, v any) (Marshaler, error) {
	codec, err := r.GetMime(mime)
	if err != nil {
		return nil, err
	}

	if !codec.Marshals(v) {
		return nil, fmt.Errorf("%w for %T, did you register the codec?", ErrUnknownValueType, v)
	}

	return codec, nil
}

// GetDecoder returns a decoder codec for a mime and Go type.
func (r *Registry) GetDecoder(mime string, v any) (Marshaler, error) {
	codec, err := r.GetMime(mime)
	if err != nil {
		return nil, err
	}

	if !codec.Unmarshals(v) {
		return nil, fmt.Errorf("%w for %T, did you register the codec?", ErrUnknownValueType, v)
	}

	return codec, nil
}
