# 04 · Function-as-Interface

> Let a plain function satisfy an interface.

![Function-as-Interface diagram](diagram.png)

## The problem

You depend on a single-method interface, and every test needs a test double. So you write a mock struct:

```go
type mock struct {
	calls []string
	err   error
}

func (m *mock) Notify(to, _ string) error {
	m.calls = append(m.calls, to)
	return m.err
}

m := &mock{}
r := notify.NewRegistrar(m)
```

Ten lines for one behavior. Then a test needs a failure on the second call, another needs a delay, another needs to inspect the message: the mock grows a field, a flag, a hook, for each scenario. Soon it is a small framework that every test depends on.

## The pattern

Declare a function type with the same signature as the interface method, and give it a method that calls itself:

```go
type Notifier interface {
	Notify(to, msg string) error
}

type NotifierFunc func(to, msg string) error

func (f NotifierFunc) Notify(to, msg string) error {
	return f(to, msg)
}
```

A closure now *is* a `Notifier`. In a test, the behavior sits right next to the assertions:

```go
var got []string
n := notify.NotifierFunc(
	func(to, _ string) error {
		got = append(got, to)
		return nil
	})
r := notify.NewRegistrar(n)
```

Seven lines, and each test brings exactly the behavior it needs: a failure is `return errBoom`, nothing to add to a shared mock.

This is the same trick the standard library uses: `http.HandlerFunc` adapts a function to `http.Handler` (see [pattern 3](../03-higher-order-middleware)).

The test file [`compare_test.go`](compare_test.go) contains both versions of the same test, so you can compare them.

## It also makes combinators trivial

Since a function is a `Notifier`, a decorator or a combinator is just a function returning one. `Multi` fans a notification out to several notifiers:

```go
func Multi(ns ...Notifier) Notifier {
	return NotifierFunc(func(to, msg string) error {
		var errs []error
		for _, n := range ns {
			if err := n.Notify(to, msg); err != nil {
				errs = append(errs, err)
			}
		}
		return errors.Join(errs...)
	})
}
```

## API

| Name | Purpose |
|---|---|
| `Notifier` | The single-method interface, declared where it is consumed |
| `NotifierFunc` | Adapts a function to `Notifier`; a nil func returns `ErrNilFunc` instead of panicking |
| `ConsoleNotifier` | A struct implementation: real, stateful (holds an `io.Writer`) |
| `Multi(ns...)` | Fans out to every notifier, in order; attempts all; joins the errors |
| `NewRegistrar(n)` / `Register(email)` | A small consumer to exercise the pattern |

## ⚠️ When to avoid it

This is the "watch out" column of the series, and it matters more than the code.

- **Only for single-method interfaces.** A function has one signature, so it can only stand in for one method. For two or more methods, write a struct. (A struct with one function field per method works, but if you need it often, the interface is probably too big. As the Go proverb says, the bigger the interface, the weaker the abstraction.)
- **Real, stateful implementations stay structs.** `ConsoleNotifier` holds a writer and could hold a connection, a pool, a config. The adapter is for tests, glue and small combinators, not a replacement for types.
- **Function values are not comparable.** An interface holding a `NotifierFunc` panics at runtime if you compare it with `==` or use it as a map key. Don't.
- **Closures capture variables.** A test double that appends to a captured slice is a data race if the code under test calls it from several goroutines. Protect it with a mutex or a channel, and run tests with `-race`.
- **Nil functions.** `http.HandlerFunc(nil)` panics when called. Here, `NotifierFunc(nil)` returns `ErrNilFunc`: a nil func travelling through an interface is a classic way to hit that, and an error is friendlier than a panic.
- **Anonymous behavior is harder to debug.** A closure has no name in a log or a `%v`. If a test double gets complex, give it a name.
- **Real I/O code would take a `context.Context`.** It is left out here to keep the pattern visible; the adapter works identically with it.

## Cost

Measured with `go test -bench=. -benchmem` (Go 1.22, Xeon 2.3 GHz), called through the interface as a consumer would:

| Benchmark | ns/op | allocs/op |
|---|---|---|
| Struct implementation | ~1.4 | 0 |
| `NotifierFunc` | ~1.6 to 2.7 | 0 |
| `NotifierFunc` capturing state | ~1.8 | 0 |
| `Multi` of three notifiers | ~17 | 0 |

At this scale the measurements are noisy, but the conclusion is stable: the adapter costs about one nanosecond more than a struct, and no allocation. It is irrelevant next to anything that does real work. Numbers depend on your machine: run it yourself.

## Run it

```bash
go test -race ./04-function-as-interface
go test -bench=. -benchmem ./04-function-as-interface
```

## Files

| File | Content |
|---|---|
| [`notify.go`](notify.go) | The package: interface, adapter, `ConsoleNotifier`, `Multi`, `Registrar` |
| [`compare_test.go`](compare_test.go) | The same test with a struct mock and with the adapter |
| [`notify_test.go`](notify_test.go) | Behavior, errors, nil func, `Multi` semantics |
| [`example_test.go`](example_test.go) | Runnable examples (shown on pkg.go.dev) |
| [`bench_test.go`](bench_test.go) | Struct vs adapter, through the interface |

## Further reading

- [`http.HandlerFunc`](https://pkg.go.dev/net/http#HandlerFunc): the canonical example, in the standard library.
- Rob Pike, *Go Proverbs*: "The bigger the interface, the weaker the abstraction."
