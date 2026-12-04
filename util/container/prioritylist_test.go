package container

import (
	"sync"
	"testing"
)

type element string

const (
	first  element = "first"
	second element = "second"
	third  element = "third"
)

func TestPriorityListOrder(t *testing.T) {
	l := NewPriorityList[element]()

	for _, e := range []struct {
		item     element
		priority int
	}{{third, 300}, {first, 100}, {second, 200}} {
		err := l.Add(e.item, e.priority)
		if err != nil {
			t.Fatalf("add: %v", err)
		}
	}

	var got []element
	for _, item := range l.Iterate(false) {
		got = append(got, item)
	}

	for i, want := range []element{first, second, third} {
		if got[i] != want {
			t.Errorf("position %d: got: %v, want: %v", i, got[i], want)
		}
	}

	got = nil
	for _, item := range l.Iterate(true) {
		got = append(got, item)
	}

	for i, want := range []element{third, second, first} {
		if got[i] != want {
			t.Errorf("position %d: got: %v, want: %v", i, got[i], want)
		}
	}
}

// Components may be added from concurrent providers, which need not run on one
// goroutine. Run this with -race.
func TestPriorityListConcurrent(t *testing.T) {
	l := NewPriorityList[element]()

	var wg sync.WaitGroup

	for i := range 16 {
		wg.Go(func() {
			err := l.Add("item", i)
			if err != nil {
				t.Errorf("add: %v", err)
			}

			for range l.Iterate(false) { //nolint:revive
			}
		})
	}

	wg.Wait()

	if got, want := l.Len(), 16; got != want {
		t.Errorf("got: %d, want: %d", got, want)
	}
}
