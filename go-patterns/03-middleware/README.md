# 03 · Higher-Order Middleware

![Higher-Order Middleware diagram](diagram.png)

## The problem

Every HTTP handler ends up doing five things that have nothing to do with its job:

```go
func getInvoice(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	defer func() { /* recover from panics */ }()
	if !validToken(r) { /* 401 */ return }
	// ... the actual business logic ...
	log.Printf("%s %s %d %s", r.Method, r.URL.Path, status, time.Since(start))
}
```

Copy-paste it into 30 handlers, forget it in one, and you get a security hole or a blind spot.

## The pattern

A middleware is a function that takes a handler and returns a new handler. It wraps the next one, does something before and/or after, and calls it (or not):

```go
type Middleware func(http.Handler) http.Handler

h := middleware.Chain(mux,
	middleware.Logging(logger),        // outermost
	middleware.Recover(logger),
	middleware.RequireToken(token),    // closest to the handler
)
```

`Chain(h, A, B, C)` is `A(B(C(h)))`: **the first one listed is the outermost layer**. A request goes in through A, B, C, reaches the handler, and the response comes back out through C, B, A.

The handlers shrink back to their actual job, and each concern is written and tested once.

## API

| Name | Purpose |
|---|---|
| `Middleware` | `func(http.Handler) http.Handler`, the de facto standard signature |
| `Chain(h, mws...)` | Wraps `h`; first middleware is the outermost; `nil` entries are ignored |
| `Logging(logger)` | One line per request: method, path, **final** status, duration |
| `Recover(logger)` | Turns a panic into a 500 and logs it; lets `http.ErrAbortHandler` through |
| `RequireToken(token)` | 401 unless `Authorization: Bearer <token>`; constant-time compare; fails closed on an empty token |

## ⚠️ Watch out: order is behavior

This is the "watch out" column of the series, and it matters more than the code. Two layers swapped change what your system does:

```go
// Logging outside auth: a rejected request is logged with status=401.
middleware.Chain(h, middleware.Logging(l), middleware.RequireToken(tok))

// Auth outside logging: a rejected request never reaches Logging. No log line at all.
middleware.Chain(h, middleware.RequireToken(tok), middleware.Logging(l))
```

Both compile. Both work in a demo. Only one gives you a log of the attacks. The tests make it explicit: see `TestOrderChangesWhatIsLogged` and `Example_order`.

Rules of thumb:

- **Declare the whole chain in one place**, in one `Chain(...)` call, so the order can be read top to bottom.
- **Keep it short.** Ten layers are hard to reason about and to debug; each one is one more place a request can silently stop.
- **Test the order**, not only each middleware. A test that sends a rejected request and checks what was logged takes ten lines.
- **Put the observers outside** (logging, metrics, tracing) so they see the final outcome, and the guards (auth, rate limiting) inside.
- **Wrapping a `ResponseWriter` can hide `Flusher`, `Hijacker`...** The `statusRecorder` here implements `Unwrap()`, so `http.ResponseController` (Go 1.20+) still reaches the original writer. `TestLoggingKeepsResponseControllerWorking` proves it.
- **Middleware is shared state across requests.** Anything it mutates must be safe for concurrent use.
- **Per-route concerns don't belong in a global chain.** Apply a middleware to the handlers that need it instead.

## Design choices in this implementation

| Choice | Why |
|---|---|
| Standard `func(http.Handler) http.Handler` | Interoperable with `net/http` and the routers and chaining libraries (e.g. [alice](https://github.com/justinas/alice)) built on it. |
| `Chain` iterates in reverse | So the code reads in the order the request travels. |
| `Logging` records the *final* status | A `statusRecorder` captures the first non-1xx `WriteHeader`, or the implicit 200. |
| `Recover` re-panics `http.ErrAbortHandler` | It is the standard way for a handler to abort a response on purpose. |
| `RequireToken` hashes before comparing | Constant-time on the digests: neither the content nor the length of the token leaks. |
| `RequireToken("")` rejects everything | Fail closed: a missing config must never mean "open". |
| Standard library only | No dependencies. |

## Cost

Measured with `go test -bench=. -benchmem` (Go 1.22, Xeon 2.3 GHz):

| Benchmark | ns/op | allocs/op |
|---|---|---|
| Handler alone | ~35 | 0 |
| + 1 no-op layer | ~37 | 0 |
| + 5 no-op layers | ~50 | 0 |
| + 10 no-op layers | ~74 | 0 |
| Real stack (Logging + Recover + RequireToken, logger to `io.Discard`) | ~1,400 | 3 |

A layer costs about 3 to 4 ns: one extra function call, no allocation. The real stack is 1,000+ ns because **formatting a log line is expensive, not because of the layering**. Numbers depend on your machine, and the per-layer figures are small enough to be noisy: run it yourself.

## Run it

```bash
go test -race ./03-higher-order-middleware
go test -bench=. -benchmem ./03-higher-order-middleware
```

## Files

| File | Content |
|---|---|
| [`middleware.go`](middleware.go) | `Middleware` and `Chain` |
| [`builtin.go`](builtin.go) | `Logging`, `Recover`, `RequireToken` and the `statusRecorder` |
| [`middleware_test.go`](middleware_test.go) | Onion order, nil handling, status capture, panics, auth table, order-changes-behavior |
| [`example_test.go`](example_test.go) | Runnable examples (shown on pkg.go.dev) |
| [`helpers_test.go`](helpers_test.go) | Deterministic logger and request helper |
| [`bench_test.go`](bench_test.go) | Cost of layers and of the real stack |