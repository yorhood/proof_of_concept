# 07 · Pure Core / Imperative Shell

> Decide in the core. Act in the shell.

![Pure Core / Imperative Shell diagram](diagram.png)

This is the finale of the series: it assembles the six previous patterns in one small, realistic feature.

## The problem

Business rules tangled with the outside world:

```go
inv := db.Get(tok)                // I/O
if time.Now().After(inv.Exp) {    // clock
	return ErrExpired
}
inv.Used = true
return db.Save(inv)               // I/O
```

To test "an invite expires after 72 hours" you must mock the clock, or sleep, or spin up a database. The rule itself is one `if`, but everything around it makes it slow, flaky and hard to reason about. Randomness (`rand`, `uuid.New()`), environment variables and global state do the same.

## The pattern

Split the program in two, with a one-way dependency (the shell imports the core, never the reverse):

- **A pure core** ([`core/`](core)): deterministic functions that take **values** in and return **decisions** out. They never read the clock, never generate randomness, never do I/O. What they need (the current time, a token) is passed as an argument.
- **A thin imperative shell** ([`shell.go`](shell.go)): does everything the core cannot, always in the same three steps:

```go
func (s *Service) Redeem(token, by string) (core.Invite, error) {
	// 1. GATHER: read the world
	now := s.clock.Now()
	inv, err := s.store.Get(token)
	if err != nil {
		return core.Invite{}, err
	}

	// 2. DECIDE: a pure function, no side effect
	next, err := core.Redeem(inv, by, now)
	if err != nil {
		return core.Invite{}, err
	}

	// 3. ACT: perform the effect the decision calls for
	return next, s.store.Save(next)
}
```

(Simplified: see `shell.go` for the lock and the error wrapping.)

And the core:

```go
func Redeem(inv Invite, by string, now time.Time) (Invite, error) {
	switch {
	case inv.Redeemed():
		return Invite{}, ErrAlreadyRedeemed
	case inv.Expired(now):
		return Invite{}, ErrExpired
	}
	inv.RedeemedBy = by
	inv.RedeemedAt = now
	return inv, nil
}
```

## The payoff: testing without doubles

The core test for expiry:

```go
late := t0.Add(73 * time.Hour)
_, err := core.Redeem(inv, "bob", late)
// err is core.ErrExpired
```

No mock, no fake clock, no sleep, no I/O. 73 hours of waiting, tested in 0.00 s (`TestRedeemExpiryBoundary` also checks the exact boundary: valid one nanosecond before expiry, expired exactly at expiry). `core/core_test.go` contains no test double at all.

The shell is tested with closures, as in [pattern 4](../04-function-as-interface): a clock is `ClockFunc(func() time.Time { return w.now })`, and "time travel" is `w.now = w.now.Add(73 * time.Hour)`. See `helpers_test.go`.

## The boundary is enforced by a test

A convention that nobody checks decays. [`arch_test.go`](arch_test.go) parses the core's source and fails if it:

- imports anything outside a short allow-list (`errors`, `strings`, `time` for the *types*, and the two pure sibling packages); or
- calls anything in `time` that reads the clock or waits (`Now`, `Since`, `Until`, `Sleep`, `After`, `Tick`, timers...).

The guard itself is tested (`TestTheGuardCatchesLeaks`), and I checked it against the real file: I temporarily added `time.Now()` to `core/core.go` and the build failed with `core/core.go:46:39: forbidden call time.Now`; I temporarily imported `os` and it failed with `forbidden import "os"`. Then I restored the file.

It is a **guard, not a proof**: it cannot see a global variable or a hidden goroutine. Code review still matters. But it turns the most common leaks into a red build.

## How the six previous patterns compose here

| # | Pattern | Where it shows up |
|---|---|---|
| 1 | [Result[T]](../01-result) | `core.Issue` is a `Result` pipeline: normalize email, check TTL, check token, build the invite |
| 2 | [Functional Options](../02-functional-options) | `NewService(store, WithClock(...), WithTTL(...), ...)`: real dependencies by default, overridable |
| 3 | [Higher-Order Middleware](../03-higher-order-middleware) | `Logged(notifier)` wraps a notifier in the same spirit: a function from a thing to a thing of the same kind |
| 4 | [Function-as-Interface](../04-function-as-interface) | `ClockFunc`, `TokenFunc`, `notify.NotifierFunc`: test doubles are closures. `Store` has three methods, so it stays a struct (`MemoryStore`), exactly as pattern 4 warns |
| 5 | [Generic Map/Filter](../05-generic-map-filter) | `core.DueReminders` uses `FilterMap`: one pass, one allocation, as pattern 5 recommends |
| 6 | [Immutability by Copy](../06-immutability-by-copy) | `Invite` is a value: `Redeem` returns a **new** invite and never touches the original. It is flat (no slice, map or pointer), so a plain copy is a complete copy |

## ⚠️ Watch out: isolate every hidden dependency

This is the "watch out" column of the series, and it matters more than the code. The pattern only works if **nothing** impure leaks into the core.

- **Hidden dependencies are everywhere:** `time.Now()`, `rand`, `uuid.New()`, `os.Getenv`, global variables, singletons, a logger, and even **map iteration order**, which is random in Go. That last one is why `MemoryStore.All` sorts its result: the core must never see that randomness. The guard test catches the common leaks (imports, clock calls), not all of them.
- **Pass values, not capabilities.** The core takes `now time.Time`, not a `Clock`. The moment the core receives an interface it can call to do something, effects are creeping back in.
- **Keep the shell thin.** If you write an `if` in the shell that decides a business outcome, move it into the core. In this code the shell only branches on errors.
- **Atomicity belongs to the shell.** The core is pure, so it cannot stop two requests from redeeming the same invite: "load, decide, save" must not interleave. `TestConcurrentRedeemsSucceedExactlyOnce` fires 50 concurrent redeems and checks that exactly one wins. The mutex in `Service` is enough for one process; with a database you need a conditional update.
- **Effects can fail after the decision.** If the invite is saved but the email fails, you have a partial failure. Here it is documented (the invite is kept and returned, the error says it was not delivered), but a production system needs retries or an outbox.
- **The core wants its data up front.** `SendReminders` loads every invite so the core can decide who is due. The core computes it in about 5 ms for 100,000 invites, but loading them is the real cost. At scale, push the filter into the query: you then trade some purity for performance, knowingly.
- **Don't log secrets or personal data.** `Logged` logs the outcome only, never the recipient or the message (which holds the token). `TestLoggedNotifierLogsTheOutcomeButNeverTheContent` proves it.
- **Don't over-apply.** A tiny script or a CRUD with no business rule has nothing to put in a core: the split would be empty ceremony.

## Cost

Measured with `go test -bench=. -benchmem` (Go 1.22, Xeon 2.3 GHz). Machine dependent; run it yourself.

| Benchmark | Time | Allocs |
|---|---|---|
| `core.Issue` (validation pipeline) | ~170 to 190 ns | 0 |
| `core.Redeem` | ~46 ns | 0 |
| Shell `Invite` (fake clock, token and notifier, in-memory store) | ~250 to 300 ns | 1 |
| `core.DueReminders`, 1,000 invites | ~33 µs | 2 |
| `core.DueReminders`, 100,000 invites | ~5 ms | 2 |

The core is cheap because it is plain computation. The architecture costs a few extra parameters and one layer of indirection, not performance.

## Run it

```bash
go test -race ./07-pure-core-imperative-shell/...
go test -bench=. -benchmem ./07-pure-core-imperative-shell

# The shell wired to the real clock, real randomness and the console:
go run ./07-pure-core-imperative-shell/cmd/invites
```

Don't run the benchmarks with a huge `-benchtime`: `DueReminders` on 100,000 invites is the heavy one.

## Files

| File | Content |
|---|---|
| [`core/core.go`](core/core.go) | The pure core: `Issue`, `Redeem`, `DueReminders`, `Invite` |
| [`core/core_test.go`](core/core_test.go) | Core tests: no mock, no clock, no sleep, no I/O |
| [`shell.go`](shell.go) | The shell: `Service`, `Clock`, `TokenSource`, `Store`, `MemoryStore`, `Logged` |
| [`shell_test.go`](shell_test.go) | Shell tests with closures; concurrency, partial failures, defaults |
| [`helpers_test.go`](helpers_test.go) | The fake world: a clock you can move, deterministic tokens, a recording notifier |
| [`arch_test.go`](arch_test.go) | The guard that keeps the core pure, and its own tests |
| [`example_test.go`](example_test.go) | Runnable examples (shown on pkg.go.dev) |
| [`bench_test.go`](bench_test.go) | Cost of the core and of the shell |
| [`cmd/invites`](cmd/invites/main.go) | The shell wired to the real world |

## Further reading

- Gary Bernhardt, *Boundaries* (talk, 2012) and the *Functional Core, Imperative Shell* screencast, both on [Destroy All Software](https://www.destroyallsoftware.com/talks/boundaries): where the idea was popularized.
