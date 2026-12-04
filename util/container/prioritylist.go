package container

import (
	"iter"
	"slices"
	"sort"
	"sync"
)

// PriorityListElement needs to be implemented by every interface.
type PriorityListElement[T any] struct {
	Item     T
	Priority int
}

// NewPriorityList creates a new priority list of elements.
func NewPriorityList[T any]() *PriorityList[T] {
	return &PriorityList[T]{
		elements: []PriorityListElement[T]{},
	}
}

// PriorityList is a priority list of elements.
//
// It is safe for concurrent use, as components may be added from concurrent
// providers.
type PriorityList[T any] struct {
	mu       sync.RWMutex
	elements []PriorityListElement[T]
}

// Add adds a new element with the given priority to the list.
//
// The error return is always nil, it is kept because callers all over the
// ecosystem check it.
func (c *PriorityList[T]) Add(element T, priority int) error {
	item := PriorityListElement[T]{
		Item:     element,
		Priority: priority,
	}

	c.mu.Lock()
	c.elements = append(c.elements, item)
	c.mu.Unlock()

	return nil
}

// Len returns the number of elements in the list.
func (c *PriorityList[T]) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return len(c.elements)
}

// Iterate clones the internal list, sorts it and then returns a new iterator
// over the elements of the priority list.
//
// The clone is taken when Iterate is called, elements added afterwards are not
// part of the returned sequence.
// Requires Go 1.23 or later.
func (c *PriorityList[T]) Iterate(reversed bool) iter.Seq2[int, T] {
	c.mu.RLock()
	elements := slices.Clone(c.elements)
	c.mu.RUnlock()

	sort.SliceStable(elements, func(p, q int) bool {
		return elements[p].Priority < elements[q].Priority
	})

	return func(yield func(int, T) bool) {
		if reversed {
			for _, e := range slices.Backward(elements) {
				if !yield(e.Priority, e.Item) {
					return
				}
			}
		} else {
			for i := 0; i <= len(elements)-1; i++ {
				if !yield(elements[i].Priority, elements[i].Item) {
					return
				}
			}
		}
	}
}
