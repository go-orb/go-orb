package container

import (
	"sync"
)

// A Pool is a generic wrapper around a sync.Pool.
//
// The sync.Pool is held by pointer, copies of a Pool share the same underlying
// pool instead of copying a lock.
type Pool[T any] struct {
	pool *sync.Pool
}

// NewPool creates a new Pool with the provided new function.
//
// The equivalent sync.Pool construct is "sync.Pool{New: fn}".
func NewPool[T any](fn func() T) Pool[T] {
	p := &sync.Pool{}
	if fn != nil {
		p.New = func() any { return fn() }
	}

	return Pool[T]{
		pool: p,
	}
}

// Get is a generic wrapper around sync.Pool's Get method.
func (p *Pool[T]) Get() T {
	v, ok := p.pool.Get().(T)
	if !ok {
		var zero T
		return zero
	}

	return v
}

// Put is a generic wrapper around sync.Pool's Put method.
func (p *Pool[T]) Put(x T) {
	p.pool.Put(x)
}
