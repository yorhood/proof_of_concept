# 01 · Result[T]

![Result[T] diagram](diagram.png)

## The problem

A pipeline with several fallible steps produces the same block over and over:

```go
func Process(raw string) (Receipt, error) {
	qty, err := strconv.Atoi(raw)
	if err != nil {
		return Receipt{}, err
	}
	qty, err = validate(qty)
	if err != nil {
		return Receipt{}, err
	}
	qty, err = reserve(qty)
	if err != nil {
		return Receipt{}, err
	}
	return toReceipt(qty), nil
}
```

Three steps, three identical checks. The business logic is the part *between* the checks.

## The pattern

Wrap the value and its error in a single type. Each step runs only if the previous one succeeded. The first error short-circuits the rest (the "railway" in the diagram).

```go
func Process(raw string) result.Result[Receipt] {
	n := result.Of(strconv.Atoi(raw))
	n = result.AndThen(n, validate)
	n = result.AndThen(n, reserve)
	return result.Map(n, toReceipt)
}
```

Same behavior, same errors (`errors.Is` and `errors.As` still work), 13 lines down to 4.

## API

| Function / method | Purpose |
|---|---|
| `Ok(v)` | Successful `Result` holding `v` |
| `Err[T](err)` | Failed `Result` holding `err` (a `nil` error becomes `ErrNilError`) |
| `Of(v, err)` | Lifts a `(T, error)` pair: `result.Of(strconv.Atoi(s))` |
| `AndThen(r, f)` | Applies a **fallible** `func(T) (U, error)`; skipped if `r` is an error |
| `Map(r, f)` | Applies an **infallible** `func(T) U`; skipped if `r` is an error |
| `r.Get()` | Back to the idiomatic `(T, error)`. Use it at API boundaries |
| `r.OrElse(fallback)` | The value, or `fallback` on error |
| `r.IsOk()` | Reports success |

The whole package is under 90 lines, comments included. Read it: [`result.go`](result.go).

## ⚠️ When to avoid it

This is the "watch out" column of the series, and it matters more than the code.

- **Don't replace `(T, error)` everywhere.** It is Go's idiom: tooling, linters, and every reviewer expect it. Keep it in your public APIs.
- **Use `Result[T]` inside a pipeline of 3+ fallible steps**, and convert back with `Get()` at the boundary:

  ```go
  func (s *Service) Order(raw string) (Receipt, error) {
      return Process(raw).Get() // callers never see Result[T]
  }
  ```
- **For one or two steps, plain `if err != nil` is clearer.** The pattern pays off with length.
- **Go methods can't have type parameters.** Steps that change the value type (`T → U`) are package-level functions (`AndThen`, `Map`), not method chains like in Rust or Scala. That's why the example reuses a variable instead of nesting calls.
- **The zero value is a successful `Result`** holding the zero value of `T`. Build failures with `Err`, never with `Result[T]{}`.

## Cost

Measured with `go test -bench=. -benchmem` (Go 1.22, Xeon 2.3 GHz, success path):

| Version | ns/op | allocs/op |
|---|---|---|
| Classic `(T, error)` | ~5 | 0 |
| `Result[T]` | ~11 | 0 |

No extra allocation, a few nanoseconds of overhead (the `Result` is passed by value). Irrelevant next to any I/O, but don't use it in a tight inner loop. Run it yourself: numbers depend on your machine.

## Run it

```bash
go test -race ./01-result
go test -bench=. -benchmem ./01-result
```

## Files

| File | Content |
|---|---|
| [`result.go`](result.go) | The package |
| [`result_test.go`](result_test.go) | Unit tests, incl. short-circuit and equivalence with the classic version |
| [`example_test.go`](example_test.go) | Runnable examples (shown on pkg.go.dev) |
| [`order_test.go`](order_test.go) | The tiny order domain shared by tests, examples and benchmarks |
| [`bench_test.go`](bench_test.go) | Classic vs `Result[T]` benchmarks |
