# go-patterns

[![CI](https://github.com/YOUR_USERNAME/go-patterns/actions/workflows/ci.yml/badge.svg)](https://github.com/YOUR_USERNAME/go-patterns/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/YOUR_USERNAME/go-patterns.svg)](https://pkg.go.dev/github.com/YOUR_USERNAME/go-patterns)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Seven functional patterns for mature Go code, each with **tested code**, a **diagram**, and an honest section on **when not to use it**.

Companion repo of the LinkedIn series *Go Patterns*. Every pattern is judged on two columns: what it gives you, and what to watch out for.

## The series

| # | Pattern | Main gain in mature code | Watch out for | Status |
|---|---------|--------------------------|---------------|--------|
| 1 | [**Result[T]**](01-result) | Clean chaining of fallible operations | Don't replace the `(T, error)` idiom everywhere | ✅ Available |
| 2 | **Functional Options** | Evolvable API without breaking constructors | Avoid piling up options for mandatory fields | 🔜 Coming soon |
| 3 | **Higher-Order Middleware** | Clean reuse of cross-cutting concerns | Keep execution order clear and readable | 🔜 Coming soon |
| 4 | **Function-as-Interface** | Fast tests without verbose mock structs | Limited to single-method interfaces | 🔜 Coming soon |
| 5 | **Generic Map/Filter** | Declarative, typed transformations | Mind the allocations on very large volumes | 🔜 Coming soon |
| 6 | **Immutability by copy** | Fewer side effects and data races | CPU/memory cost with large structs | 🔜 Coming soon |
| 7 | **Pure Core / Imperative Shell** | High testability, architectural clarity | Isolate dependencies well (clock, randomness, I/O) | 🔜 Coming soon |

## Run it

```bash
git clone https://github.com/YOUR_USERNAME/go-patterns.git
cd go-patterns

go test -race ./...                 # tests + runnable examples
go test -bench=. -benchmem ./...    # benchmarks
```

Requires Go 1.22+.

## Conventions

- **One folder per pattern**, with its own README, code, tests and diagram.
- **Standard library only.** No dependencies.
- **Every claim is testable.** If a README says "same behavior", a test proves it. If it says "costs X", a benchmark measures it.
- **Every pattern documents its limits.** A pattern without a "when to avoid it" section is just a trick.

## License

[MIT](LICENSE)
