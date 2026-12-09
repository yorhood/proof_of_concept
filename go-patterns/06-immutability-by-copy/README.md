# 06 · Immutability by Copy

> Never mutate. Return a new version.

![Immutability by Copy diagram](diagram.png)

## The problem

Shared, mutable state is where the two worst kinds of bugs come from:

- **"Who changed my slice?"** A function receives a slice or a pointer, modifies it, and the caller finds out three layers later.
- **Data races.** One goroutine appends while others iterate. It works on your laptop and crashes in production on a Friday night.

```go
// writer
cart.items = append(cart.items, it)

// readers, meanwhile
for _, it := range cart.items {
	total += it.Qty
}
```

## The pattern

Make the type a **value**: nothing modifies it. Every "change" returns a new version, and the old ones stay valid and unchanged:

```go
v1 := cart.New("ada", cart.Item{SKU: "book", Qty: 1, PriceCents: 1500})
v2 := v1.Add(cart.Item{SKU: "pen", Qty: 2, PriceCents: 200})
v3 := v1.Add(cart.Item{SKU: "mug", Qty: 1, PriceCents: 900})
// v1 still has 1 item. v2 and v3 are independent siblings.
```

## Go has no immutable types: three rules

Immutability here is a discipline, enforced by encapsulation and tested. Each rule exists because of a real trap.

**1. Unexported fields, value receivers.** Nothing outside the package can reach the data, and no method modifies its receiver.

**2. Never append to a slice someone else holds: allocate.**
Appending to a slice with spare capacity writes into a backing array that other versions share. Two "new versions" then overwrite each other:

```go
spare := make([]Item, 2, 4)      // len 2, cap 4: common after any append
left := append(spare, x)
right := append(spare, y)        // left[2] is now y, not x
```

`TestWhyAddAlwaysCopies` proves it, then shows that `Cart.Add` does not have the problem.

**3. Copy what the caller can still reach, in and out.**
A struct copy is **shallow**: slices, maps and pointers inside it are still shared. So `Add` clones the items it receives (the caller keeps its own `Tags` slice), and `Items()` returns a deep copy (the caller cannot modify the cart through it). See `TestAddClonesTheCallersData` and `TestItemsReturnsADeepCopy`.

A consequence of rule 3 is that versions can safely **share** the data no caller can reach: `Add` only deep-copies the *new* items, and reuses the existing ones. That is why `v2` and `v3` above cost one slice copy, not a deep clone.

## The payoff: lock-free reads, safe writes

Because versions are immutable, a reader can hold one without any lock, and it never changes under its feet. `Shared` publishes the current version with an `atomic.Pointer`:

```go
var shared cart.Shared

// writer: publish a new version
shared.Update(func(c cart.Cart) cart.Cart { return c.Add(it) })

// readers: take an immutable snapshot
total := shared.Load().Total()
```

`Update` is a compare-and-swap loop: if another writer got in first, the function is simply run again on the new version. That is only safe because versions are immutable **and the function is pure**.

### See it with the race detector

`cmd/racedemo` runs the same workload both ways:

```bash
go run -race ./06-immutability-by-copy/cmd/racedemo -mode=shared   # DATA RACE
go run -race ./06-immutability-by-copy/cmd/racedemo -mode=copy     # clean
```

I ran both while writing this: `-mode=shared` prints `WARNING: DATA RACE` (a write by the appending goroutine against a read by an iterating one) and exits with status 66, which `go run` reports as `exit status 66`. That is expected: the program is deliberately wrong. `-mode=copy` prints `immutable snapshots:  items = 2000` and exits cleanly.

`TestSharedUpdateLosesNoUpdates` (8 writers × 200 updates) and `TestSharedReadersSeeConsistentSnapshots` run under `go test -race` too.

## API

| Name | Purpose |
|---|---|
| `New(owner, items...)` | A cart holding copies of `items` |
| `c.Add(items...)` | New cart with the items appended. **One copy, however many items** |
| `c.Remove(sku)` | New cart without the matching items |
| `c.WithOwner(o)` | New cart with another owner; items are shared |
| `c.Items()` | A deep copy of the items |
| `c.Len()`, `c.Total()`, `c.Owner()` | Read-only accessors |
| `Shared` | `Load()` a snapshot, `Update(f)` to publish a new version; the zero value is ready to use |

## ⚠️ Watch out: every change copies

This is the "watch out" column of the series, and it matters more than the code. A new version costs a copy, and the cost grows with the size of the data. Measured with `go test -bench=. -benchmem` (Go 1.22, Xeon 2.3 GHz; each figure is a rough order of magnitude, machine dependent):

**One `Add` copies the whole cart** (`BenchmarkAddOneItem`):

| Cart size | Time | Memory |
|---|---|---|
| 10 items | ~0.3 µs | 0.6 KB |
| 1,000 items | ~20 µs | 56 KB |
| 100,000 items | ~2.8 ms | 5.3 MB |

**Chained changes are quadratic** (`BenchmarkBuild5000Items`):

| Way of building a 5,000-item cart | Time | Memory | Allocs |
|---|---|---|---|
| Mutable `append` | ~0.3 ms | 1.0 MB | 16 |
| `Add` once per item | ~190 ms | 685 MB | 5,000 |
| One `Add(items...)` | ~0.14 ms | 0.3 MB | 1 |

Calling `Add` in a loop copies 1 item, then 2, then 3... For 5,000 items that is 1,200 to 1,400 times slower than a single batch `Add` (the five runs I made all landed in that range). **Batch your changes.** That is why `Add` is variadic.

**Passing a large struct by value copies it** (`BenchmarkPassStruct`):

| Struct size | By value | By pointer |
|---|---|---|
| 512 B | ~8.5 ns | ~1.2 ns |
| 4 KB | ~43 ns | ~1.5 ns |
| 64 KB | ~1.3 µs | ~1.1 ns |

**Reading a snapshot is cheap**: `Shared.Load` takes about 4 ns and allocates nothing (`BenchmarkSharedLoad`).

### What to do about it

- **Keep the handle small, share the data.** `Cart` is 40 bytes (a string header and a slice header), so passing it by value is cheap; the items behind it are shared and never modified. This is exactly how Go's own `string` works: a small header over immutable bytes. Immutability is about *not mutating*, not about copying everything.
- **Batch changes**: `Add(a, b, c)`, not three `Add` calls.
- **Mutate freely what nobody else can see.** A slice you are building inside a function is not shared yet: use a plain `append`, then freeze it into the value. Immutability pays off at the boundaries, where state is shared.
- **For big collections updated constantly**, copying the whole thing on every change does not scale. Look at persistent data structures with structural sharing, or reconsider whether this state should be shared at all.

### Other things to keep in mind

- **The compiler does not enforce it.** Any code in the package can still mutate the fields, and exporting a field (or a pointer to the internals) silently breaks the guarantee. Keep the type small and the fields unexported.
- **Every version is garbage.** A write-heavy workload produces a lot of short-lived allocations, and an old version stays alive as long as any reader holds it.
- **`Update` retries.** Under heavy write contention, each retry repeats the copy and the work of `f`. For write-heavy, contended state, a `sync.Mutex` is the better tool. For read-mostly state, this pattern wins.
- **`f` must be pure.** It can run several times for one `Update`. No side effects, no shared state.
- **Reference fields need a deep copy.** Whenever you add a slice, map or pointer field to an immutable type, you must decide who clones it and when. Rule 3 is where most bugs hide.

## Run it

```bash
go test -race ./06-immutability-by-copy
go test -bench=. -benchmem ./06-immutability-by-copy
```

`BenchmarkBuild5000Items` allocates hundreds of MB per iteration in its slow case: give it a machine with a few spare GB, and avoid a large `-benchtime`.

## Files

| File | Content |
|---|---|
| [`cart.go`](cart.go) | `Cart` and `Shared` |
| [`cart_test.go`](cart_test.go) | Versions, siblings, deep copies in and out, concurrent updates and snapshots |
| [`aliasing_test.go`](aliasing_test.go) | Documents the append-aliasing trap that rule 2 avoids (internal test) |
| [`example_test.go`](example_test.go) | Runnable examples (shown on pkg.go.dev) |
| [`bench_test.go`](bench_test.go) | Cost of copies, batching, struct passing, snapshot reads |
| [`cmd/racedemo`](cmd/racedemo/main.go) | The same workload with shared state (racy on purpose) and with snapshots |

## Further reading

- [The Go Memory Model](https://go.dev/ref/mem): what is, and is not, guaranteed when goroutines share memory.
- [Introducing the Go Race Detector](https://go.dev/doc/articles/race_detector): how to read the report you get from `-mode=shared`.
- [`sync/atomic`](https://pkg.go.dev/sync/atomic#Pointer): `atomic.Pointer`, the building block of `Shared`.
