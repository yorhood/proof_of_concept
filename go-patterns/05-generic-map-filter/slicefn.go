// Package slicefn demonstrates generic Map and Filter for slices.
//
// Since Go 1.18, a transformation can be written once and stay fully typed:
// no interface{}, no reflection, no casts. Every function here:
//
//   - never modifies its input;
//   - never returns a nil slice (an empty result is an empty slice, so it
//     marshals to JSON as [] and not null);
//   - calls the function you pass exactly once per element, in order.
//
// Each call allocates ONE new slice. A chain of N steps allocates N slices:
// that is the cost to keep in mind on very large inputs (see FilterMap, and
// the README).
package slicefn

import "fmt"

// Map returns a new slice holding f applied to every element of s.
//
// The result has the same length as s and is allocated once.
func Map[T, U any](s []T, f func(T) U) []U {
	out := make([]U, len(s))
	for i, v := range s {
		out[i] = f(v)
	}
	return out
}

// Filter returns a new slice holding the elements of s for which keep
// returns true, in their original order.
//
// The result is allocated once, with the capacity of s. That makes the cost
// predictable (one allocation, never more memory than the input), but a very
// selective filter keeps a large backing array alive: see the README.
func Filter[T any](s []T, keep func(T) bool) []T {
	out := make([]T, 0, len(s))
	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

// FilterMap filters and transforms in a single pass: f returns the mapped
// value and whether to keep it.
//
// It is equivalent to Map(Filter(s, ...), ...) but allocates one slice
// instead of two, and calls one function per element instead of two.
func FilterMap[T, U any](s []T, f func(T) (U, bool)) []U {
	out := make([]U, 0, len(s))
	for _, v := range s {
		if u, ok := f(v); ok {
			out = append(out, u)
		}
	}
	return out
}

// MapErr applies the fallible function f to every element of s.
//
// It stops at the first error: f is not called on the remaining elements, the
// returned slice is nil, and the error is wrapped with the index of the
// element that failed.
func MapErr[T, U any](s []T, f func(T) (U, error)) ([]U, error) {
	out := make([]U, len(s))
	for i, v := range s {
		u, err := f(v)
		if err != nil {
			return nil, fmt.Errorf("slicefn: element %d: %w", i, err)
		}
		out[i] = u
	}
	return out, nil
}
