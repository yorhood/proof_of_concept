package slicefn_test

import (
	"fmt"
	"testing"

	slicefn "github.com/yorhood/go-patterns/05-generic-map-filter"
)

// Sinks prevent the compiler from optimizing the calls away.
var (
	sinkInts []int
)

const benchSize = 1_000_000

func source(size int) []int {
	s := make([]int, size)
	for i := range s {
		s[i] = i
	}
	return s
}

func square(v int) int { return v * v }

// The same job (square the even numbers) written three ways.

func BenchmarkPipeline(b *testing.B) {
	src := source(benchSize)

	b.Run("for-loop", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			out := make([]int, 0, len(src))
			for _, v := range src {
				if isEven(v) {
					out = append(out, square(v))
				}
			}
			sinkInts = out
		}
	})

	b.Run("Filter-then-Map", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			sinkInts = slicefn.Map(slicefn.Filter(src, isEven), square)
		}
	})

	b.Run("FilterMap", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			sinkInts = slicefn.FilterMap(src, func(v int) (int, bool) {
				return square(v), isEven(v)
			})
		}
	})
}

// Three ways to size the result of a filter. Filter uses "prealloc": see the
// README for why.

func filterGrow[T any](s []T, keep func(T) bool) []T {
	out := make([]T, 0)
	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

func filterTwoPass[T any](s []T, keep func(T) bool) []T {
	count := 0
	for _, v := range s {
		if keep(v) {
			count++
		}
	}
	out := make([]T, 0, count)
	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

func BenchmarkFilterStrategies(b *testing.B) {
	src := source(benchSize)

	strategies := []struct {
		name string
		fn   func([]int, func(int) bool) []int
	}{
		{"grow", filterGrow[int]},
		{"prealloc", slicefn.Filter[int]},
		{"two-pass", filterTwoPass[int]},
	}

	for _, keepPct := range []int{1, 50, 100} {
		keep := func(v int) bool { return v%100 < keepPct }
		for _, st := range strategies {
			b.Run(fmt.Sprintf("keep%d%%/%s", keepPct, st.name), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					sinkInts = st.fn(src, keep)
				}
			})
		}
	}
}
