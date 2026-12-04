package container

import (
	"errors"
	"testing"
)

func TestMap(t *testing.T) {
	m := NewMap[string, int]()

	if !m.Add("one", 1) {
		t.Error("adding a new key should return true")
	}

	// Add keeps the first value.
	if m.Add("one", 11) {
		t.Error("adding an existing key should return false")
	}

	if got, ok := m.Get("one"); !ok || got != 1 {
		t.Errorf("got: %d/%v, want: 1/true", got, ok)
	}

	// Set overwrites.
	m.Set("one", 11)

	if got, _ := m.Get("one"); got != 11 {
		t.Errorf("got: %d, want: 11", got)
	}

	m.Set("two", 2)

	if got, want := m.Len(), 2; got != want {
		t.Errorf("got: %d, want: %d", got, want)
	}

	if !m.Del("two") {
		t.Error("deleting an existing key should return true")
	}

	if m.Del("two") {
		t.Error("deleting a missing key should return false")
	}

	if _, ok := m.Get("nope"); ok {
		t.Error("a missing key should not be found")
	}
}

func TestMapRange(t *testing.T) {
	m := NewMap[string, int]()
	m.Set("one", 1)
	m.Set("two", 2)
	m.Set("three", 3)

	seen := 0

	m.Range(func(_ string, _ int) bool {
		seen++
		return true
	})

	if got, want := seen, 3; got != want {
		t.Errorf("got: %d, want: %d", got, want)
	}

	// Returning false stops the iteration.
	seen = 0

	m.Range(func(_ string, _ int) bool {
		seen++
		return false
	})

	if got, want := seen, 1; got != want {
		t.Errorf("got: %d, want: %d", got, want)
	}
}

type stringer string

func (s stringer) String() string { return string(s) }

func TestList(t *testing.T) {
	l := NewList[stringer]()

	err := l.Add("first")
	if err != nil {
		t.Fatalf("add: %v", err)
	}

	// Elements are identified by their String().
	err = l.Add("first")
	if !errors.Is(err, ErrExists) {
		t.Errorf("got: %v, want: %v", err, ErrExists)
	}

	err = l.Add("second")
	if err != nil {
		t.Fatalf("add: %v", err)
	}

	if got, want := len(l.List()), 2; got != want {
		t.Fatalf("got: %d, want: %d", got, want)
	}

	// Set replaces in place, it does not append.
	l.Set("first")

	if got, want := len(l.List()), 2; got != want {
		t.Errorf("got: %d, want: %d", got, want)
	}

	// Set appends what is not there yet.
	l.Set("third")

	if got, want := len(l.List()), 3; got != want {
		t.Errorf("got: %d, want: %d", got, want)
	}

	clone := l.Clone()

	l.Clear()

	if got, want := len(l.List()), 0; got != want {
		t.Errorf("got: %d, want: %d", got, want)
	}

	if got, want := len(clone.List()), 3; got != want {
		t.Errorf("the clone should be untouched, got: %d, want: %d", got, want)
	}
}

func TestSafeMap(t *testing.T) {
	m := NewSafeMap[string, int]()

	if !m.Add("one", 1) {
		t.Error("adding a new key should return true")
	}

	if m.Add("one", 11) {
		t.Error("adding an existing key should return false")
	}

	if got, ok := m.Get("one"); !ok || got != 1 {
		t.Errorf("got: %d/%v, want: 1/true", got, ok)
	}
}
