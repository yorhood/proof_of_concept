# 05 · Generic Map/Filter

> Typed, declarative transformations.

![Generic Map/Filter diagram](diagram.png)

## The problem

The same loop, over and over: iterate, test a condition, transform, append to a new slice.

```go
var emails []string
for _, u := range users {
	if u.Active {
		emails = append(emails, u.Email)
	}
}
```

The *what* ("emails of active users") is buried in the *how* (index, append, accumulator). Before Go 1.18, the only way to write it once was `interface{}` and type assertions, or reflection, or code generation.

## The pattern

Generics let you write the transformation once and keep it fully typed:

```go
func Map[T, U any](s []T, f func(T) U) []U
func Filter[T any](s []T, keep func(T) bool) []T

emails := slicefn.Map(slicefn.Filter(users, isActive), emailOf)
```

`[]User → []User → []string`, checked by the compiler at every step. Type parameters are inferred, so an existing function can be passed as is: `slicefn.Map(ids, strconv.Itoa)`.

The standard library deliberately has no `Map` or `Filter` in `slices`: I checked the package index of the latest release (Go 1.27) while writing this. It does have `slices.DeleteFunc` (an in-place filter) and, since Go 1.23, iterator helpers such as `slices.Values` and `slices.Collect`.

## API

| Function | Purpose |
|---|---|
| `Map(s, f)` | `f` applied to every element; same length as `s` |
| `Filter(s, keep)` | The elements for which `keep` is true, in order |
| `FilterMap(s, f)` | Filter and transform **in one pass**: `f` returns `(value, keep)` |
| `MapErr(s, f)` | Fallible `f`; stops at the first error, wraps it with the element index |

Guarantees, all covered by tests:

- The input is **never modified**, and the result **never aliases** it.
- Functions are called **exactly once per element, in order**.
- Results are **never nil**: an empty result is `[]`, so it marshals to JSON as `[]` and not `null`.

## ⚠️ Watch out: allocations on large volumes

This is the "watch out" column of the series, and it matters more than the code. Each call allocates a new slice, so a chain of N steps allocates N slices. Measured on 1 million ints (square the even numbers), Go 1.22, Xeon 2.3 GHz:

| Version | Time | Allocs | Memory |
|---|---|---|---|
| `for` loop | ~0.9 ms | 1 | 7.6 MB |
| `Filter` then `Map` | ~3.5 ms | 2 | 11.5 MB |
| `FilterMap` (one pass) | ~2.2 ms | 1 | 7.6 MB |

So the chain is about 3 to 4 times slower than the loop and allocates half as much memory again. In absolute terms it is a few nanoseconds per element: **irrelevant for hundreds or thousands of items, worth thinking about for millions on a hot path.** Numbers depend on your machine: run `BenchmarkPipeline`.

What to do on huge volumes, from cheapest change to biggest:

1. **Fuse the steps** with `FilterMap`: one slice, one pass, one function call per element.
2. **Write the loop.** It is idiomatic Go, and it is the fastest. Reach for `Map`/`Filter` when they make the code clearer, not by reflex.
3. **Filter in place** with `slices.DeleteFunc` when you own the slice and can afford to modify it (it also zeroes the elements past the new length).
4. **Use iterators** (Go 1.23+) to process lazily, without intermediate slices. Not used here: this module targets Go 1.22.

### A second trap: very selective filters keep a big array alive

`Filter` preallocates the capacity of its input, so a filter that keeps 1% of 1 million ints returns 10,000 elements **backed by the full 8 MB array**. If that result lives long, copy it with `slices.Clone` so the large array can be freed.

Why `Filter` preallocates (1M ints, three sizing strategies, see `BenchmarkFilterStrategies`):

| Kept | Strategy | Time | Memory | Allocs |
|---|---|---|---|---|
| 1% | grow with `append` | 2.2 ms | 0.34 MB | 19 |
| 1% | **preallocate** | 2.9 ms | 7.6 MB | 1 |
| 1% | two passes (count, then fill) | 3.5 ms | 0.08 MB | 1 |
| 50% | grow with `append` | 5.8 ms | 20.1 MB | 35 |
| 50% | **preallocate** | 3.2 ms | 7.6 MB | 1 |
| 50% | two passes | 4.8 ms | 3.8 MB | 1 |
| 100% | grow with `append` | 8.5 ms | 39.8 MB | 38 |
| 100% | **preallocate** | 3.1 ms | 7.6 MB | 1 |
| 100% | two passes | 4.6 ms | 7.6 MB | 1 |

Growing by `append` wins only when the filter is very selective, and loses badly otherwise (5x the input's size in garbage at 100%). Two passes call your predicate twice, which is wrong if it is expensive or has side effects. Preallocating has a predictable worst case: one allocation, never more memory than the input. That is the trade-off I chose; it is a judgment call, and the benchmark lets you check it on your own data.

### Other things to keep in mind

- **A `for` loop is still idiomatic Go**, and often clearer for one step, or when you need `break`, `continue`, early return or side effects.
- **Long chains hurt readability.** Past three or four steps, name the intermediate results or write the loop.
- **Elements are copied by value** into your function. For large structs, pass pointers (or indexes) to avoid copying them at every call. Pointers still point to the same values: the slice is new, the pointees are shared.
- **Keep the functions pure.** They run in order, once per element, but mutating state from inside `Map` or `Filter` is a smell. Use a loop.
- **Named slice types come back as plain slices.** `Filter(IDs{...}, ...)` returns `[]int`, not `IDs`. The standard library preserves them with signatures like `S ~[]E`; this package keeps the simpler `[]T` for readability.
- **Different from the standard library on nil.** Functions like `slices.Clone` preserve nilness, and `slices.Collect` returns nil on an empty sequence. Here results are never nil, deliberately, to avoid `null` in JSON. Pick one convention and document it.

## Design choices in this implementation

| Choice | Why |
|---|---|
| `Map` allocates `len(s)` once | Exact size known: one allocation |
| `Filter` preallocates `len(s)` | Predictable worst case: see the table above |
| `FilterMap` | The fused form, to avoid the intermediate slice |
| `MapErr` stops at the first error | Same short-circuit idea as [pattern 1](../01-result), with the element index in the error |
| Never-nil results | `[]` and not `null` in JSON |
| Standard library only | No dependencies |

## Run it

```bash
go test -race ./05-generic-map-filter
go test -bench=. -benchmem ./05-generic-map-filter
```

The benchmarks allocate tens of MB per iteration; run them on a machine with a few spare GB.

## Files

| File | Content |
|---|---|
| [`slicefn.go`](slicefn.go) | `Map`, `Filter`, `FilterMap`, `MapErr` |
| [`slicefn_test.go`](slicefn_test.go) | Behavior, ordering, immutability, aliasing, nil handling, JSON, `MapErr` short-circuit |
| [`example_test.go`](example_test.go) | Runnable examples (shown on pkg.go.dev) |
| [`bench_test.go`](bench_test.go) | Loop vs chain vs `FilterMap`, and the three `Filter` sizing strategies |

## Further reading

- [`slices`](https://pkg.go.dev/slices) package: what the standard library offers, including `DeleteFunc`, `Clone`, `Values` and `Collect`.
- [`iter`](https://pkg.go.dev/iter) package: the lazy alternative for large volumes (Go 1.23+).
