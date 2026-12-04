package container

import (
	"sync"
	"testing"
)

// Note on what is asserted here: a sync.Pool may drop any item at any time,
// every GC run empties it and `go test -race` throws away one Put in four on
// purpose. So none of these tests require a Put item to come back out again,
// they only pin down what the wrapper itself guarantees.
func TestPool(t *testing.T) {
	type Foo struct{ n int }

	n := 42

	p := NewPool(func() Foo { return Foo{n} })

	// An empty pool hands out what the new function returns.
	if got, want := p.Get().n, 42; got != want {
		t.Errorf("got: %d, want: %d", got, want)
	}

	n = 1234

	if got, want := p.Get().n, 1234; got != want {
		t.Errorf("got: %d, want: %d", got, want)
	}

	// Putting a value back must not lose the type, a Get afterwards is either
	// the pooled value or a fresh one.
	p.Put(Foo{43})

	if got := p.Get().n; got != 43 && got != 1234 {
		t.Errorf("got: %d, want: 43 (pooled) or 1234 (fresh)", got)
	}
}

// Get must always hand out a usable value, pooled or fresh.
func TestPoolAlwaysReturnsAValue(t *testing.T) {
	calls := 0

	p := NewPool(func() *int {
		calls++
		v := calls

		return &v
	})

	for range 8 {
		v := p.Get()
		if v == nil {
			t.Fatal("Get returned nil")
		}

		p.Put(v)
	}

	if calls == 0 {
		t.Error("the new function was never called")
	}
}

// The wrapper holds the sync.Pool by pointer, so copying a Pool shares the
// underlying pool instead of copying a lock.
func TestPoolCopySharesTheUnderlyingPool(t *testing.T) {
	p := NewPool(func() []byte { return make([]byte, 0, 64) })

	clone := p

	if clone.pool != p.pool {
		t.Error("a copy of a Pool should share the underlying sync.Pool")
	}
}

// Run this with -race.
func TestPoolConcurrent(t *testing.T) {
	p := NewPool(func() *[]byte {
		buf := make([]byte, 0, 8)
		return &buf
	})

	var wg sync.WaitGroup

	for range 16 {
		wg.Go(func() {
			for range 64 {
				buf := p.Get()
				if buf == nil {
					t.Error("Get returned nil")
					return
				}

				*buf = append((*buf)[:0], 'x')
				p.Put(buf)
			}
		})
	}

	wg.Wait()
}

func TestPoolNilNewAndNilInterface(t *testing.T) {
	p := NewPool[any](nil)

	got := p.Get()
	if got != nil {
		t.Fatalf("expected nil from NewPool[any](nil).Get(), got %v", got)
	}

	p2 := NewPool(func() error { return nil })

	gotErr := p2.Get()
	if gotErr != nil {
		t.Fatalf("expected nil interface from Pool.Get(), got %v", gotErr)
	}
}
