# go-patterns

[![CI](https://github.com/yorhood/proof_of_concept/actions/workflows/go-patterns.yml/badge.svg?branch=main)](https://github.com/yorhood/proof_of_concept/actions/workflows/go-patterns.yml)
[![Go version](https://img.shields.io/github/go-mod/go-version/yorhood/proof_of_concept?filename=go-patterns%2Fgo.mod)](go.mod)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Seven functional patterns for mature Go code, each with **tested code**, a **diagram**, and an honest section on **when not to use it**.

Companion repo of the LinkedIn series *Go Patterns*. Every pattern is judged on two columns: what it gives you, and what to watch out for.

## The series

| # | Pattern | Main gain in mature code | Watch out for | Status |
|---|---------|--------------------------|---------------|--------|
| 1 | [**Result[T]**](01-result) | Clean chaining of fallible operations | Don't replace the `(T, error)` idiom everywhere | ✅ Available |
| 2 | [**Functional Options**](02-functional-options) | Evolvable API without breaking constructors | Avoid piling up options for mandatory fields | ✅ Available  |
| 3 | [**Higher-Order Middleware**](03-middleware) | Clean reuse of cross-cutting concerns | Keep execution order clear and readable | ✅ Available |
| 4 | [**Function-as-Interface** ](04-function-as-interface)| Fast tests without verbose mock structs | Limited to single-method interfaces | ✅ Available |
| 5 | [**Generic Map/Filter** ](05-generic-map-filter)| Declarative, typed transformations | Mind the allocations on very large volumes | ✅ Available |
| 6 | [**Immutability by copy**](06-immutability-by-copy) | Fewer side effects and data races | CPU/memory cost with large structs | ✅ Available |
| 7 | [**Pure Core / Imperative Shell**](07-pure-core-imperative-shell) | High testability, architectural clarity | Isolate dependencies well (clock, randomness, I/O) | ✅ Available |

## Run it

```bash
git clone https://github.com/yorhood/go-patterns.git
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
