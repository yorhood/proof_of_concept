# 02 · Functional Options

![Functional Options diagram](diagram.png)

## The problem

A constructor starts with two parameters. Then a third is needed, then a fourth:

```go
NewServer(addr, timeout)                    // v1
NewServer(addr, timeout, 100)               // v2: every caller must change
NewServer(addr, timeout, 100, logger)       // v3: and again
```

Each addition is a **breaking change** at every call site. And the call sites are unreadable: what was the `100` again?

## The pattern

Required arguments stay positional. Everything optional becomes an `Option`: a small function that tweaks the object after defaults have been applied.

```go
type Option func(*Server) error

func New(addr string, opts ...Option) (*Server, error) {
	s := &Server{addr: addr, timeout: DefaultTimeout, maxConns: DefaultMaxConns /* ... */}
	for _, opt := range opts {
		if err := opt(s); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func WithMaxConns(n int) Option {
	return func(s *Server) error {
		if n < 1 {
			return fmt.Errorf("%w: max connections must be at least 1, got %d", ErrInvalidOption, n)
		}
		s.maxConns = n
		return nil
	}
}
```

Call sites now read like sentences, and old ones keep compiling when a new option is added:

```go
s, err := server.New(":8080")                                   // defaults
s, err = server.New(":8080", server.WithTimeout(5*time.Second)) // untouched by new options
s, err = server.New(":8080",
	server.WithTimeout(5*time.Second),
	server.WithMaxConns(50),
)
```

## Design choices in this implementation

| Choice | Why |
|---|---|
| `Option` returns an `error` | Options can reject invalid values; `New` reports the first failure. Errors wrap `ErrInvalidOption`, so `errors.Is` works. |
| Defaults applied *before* options | One place for defaults, and options only express differences. |
| Options applied in order, last wins | Predictable, and it makes presets overridable. |
| `nil` options are ignored | A conditional option (`var o server.Option; if x { o = ... }`) can't panic. |
| Options are plain values | Build a preset once, share it as a `[]Option`. See `Example_presets`. |
| Required `addr` is a parameter | The compiler enforces it. See below. |

## ⚠️ When to avoid it

This is the "watch out" column of the series, and it matters more than the code.

- **Don't turn mandatory fields into options.** With `New(WithAddr(":8080"))`, nothing stops a caller from forgetting the address: the failure moves from compile time to runtime. If a value is required, make it a parameter.
- **Don't create an option for everything.** Twenty `WithX` functions are as hard to discover as twenty positional arguments. If you have two or three stable parameters, a plain constructor is simpler.
- **A config struct is often better** when the configuration is loaded from a file or the environment (JSON, YAML, env tags), or when callers need to *read* and *copy* the whole configuration. Functional options are write-only by design.
- **Options are harder to discover than struct fields.** IDE autocomplete on `server.With` helps, but good godoc is essential.

## Cost

Measured with `go test -bench=. -benchmem` (Go 1.22, Xeon 2.3 GHz):

| Benchmark | ns/op | allocs/op |
|---|---|---|
| `New` with no option | ~33 | 1 |
| `New` with 3 options | ~38 | 1 |
| `New` with a reused preset | ~34 | 1 |

The single allocation is the `Server` itself: on this code the compiler inlines the option closures, so the options add a few nanoseconds and no allocation. Options built dynamically and stored (in a slice, a map, a struct field) can escape to the heap, so measure before using this on a hot path. Numbers depend on your machine.

## Run it

```bash
go test -race ./02-functional-options
go test -bench=. -benchmem ./02-functional-options
```

## Files

| File | Content |
|---|---|
| [`server.go`](server.go) | The package |
| [`server_test.go`](server_test.go) | Defaults, ordering, validation, nil options, reusable presets, caller-defined options |
| [`example_test.go`](example_test.go) | Runnable examples (shown on pkg.go.dev) |
| [`bench_test.go`](bench_test.go) | Cost of options |

## Used in the wild

The pattern is everywhere in the Go ecosystem, for example `grpc.NewServer(opts ...ServerOption)` in grpc-go and `zap.New(core, opts ...Option)` in zap.
