// Package slicemap provides simple slice & map utility functions.
package slicemap

import (
	"errors"
	"slices"
)

// Unsigned contains a list of unsigned types.
type Unsigned interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

// Signed contains a list of signed types.
type Signed interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

// Integer contains a list of integer types.
type Integer interface {
	Signed | Unsigned
}

// Float contains a list of float types.
type Float interface {
	~float32 | ~float64
}

// Ordered contains a list of ordered types.
type Ordered interface {
	Integer | Float | ~string
}

// In check if query is an element of the list.
func In[T Ordered](s []T, query T) bool {
	return slices.Contains(s, query)
}

// Lookup takes a map and will return a nested key.
func Lookup(data map[string]any, path []string) (any, error) {
	for i, key := range path {
		nd, ok := data[key]
		if !ok {
			return nil, errors.New("key not found")
		}

		if len(path)-1 == i {
			return nd, nil
		}

		data, ok = nd.(map[string]any)
		if !ok {
			return nil, errors.New("key not found")
		}
	}

	return nil, errors.New("key not found")
}

// SetValue takes a map and will assign a value at the specified path.
func SetValue(data map[string]any, path []string, value any) {
	for i, key := range path {
		if len(path)-1 == i {
			data[key] = value
			return
		}

		next, ok := data[key].(map[string]any)
		if !ok || next == nil {
			next = map[string]any{}
			data[key] = next
		}

		data = next
	}
}

func copyValue(v any) any {
	switch tv := v.(type) {
	case map[string]any:
		return CopyMap(tv)
	case []any:
		cp := make([]any, len(tv))
		for i, elem := range tv {
			cp[i] = copyValue(elem)
		}

		return cp
	case []string:
		return slices.Clone(tv)
	default:
		return v
	}
}

// CopyMap makes a deep copy of a map.
func CopyMap(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}

	cp := make(map[string]any, len(m))

	for k, v := range m {
		cp[k] = copyValue(v)
	}

	return cp
}

// Get returns a value from a map in a specified type. If either item is not
// present or of a different type, ok = false.
func Get[T any](m map[string]any, field string) (res T, ok bool) {
	value, ok := m[field]
	if !ok {
		return res, false
	}

	res, ok = value.(T)

	return res, ok
}
