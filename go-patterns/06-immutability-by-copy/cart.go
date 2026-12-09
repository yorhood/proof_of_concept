// Package cart demonstrates Immutability by Copy.
//
// A Cart is a value: no method modifies it. Every "change" returns a new
// Cart and leaves the original untouched, so a Cart can be shared between
// goroutines without locks and without data races.
//
// Go has no immutable types, so this is a discipline enforced by encapsulation
// and by three rules, each covered by tests:
//
//  1. Fields are unexported and methods use value receivers.
//  2. A new Cart never appends to the slice of an existing one: it allocates.
//     (Appending to a shared slice with spare capacity silently corrupts the
//     other versions: see TestWhyAddAlwaysCopies.)
//  3. Nothing the caller can still reach is stored or returned as is: input
//     is cloned on the way in, and Items returns a deep copy on the way out.
//
// Because of rule 3, versions of a Cart can safely share the data that no
// caller can reach: that is why Add only deep-copies the NEW items.
package cart

import (
	"slices"
	"sync/atomic"
)

// Item is a line of a cart.
type Item struct {
	SKU        string
	Qty        int
	PriceCents int
	Tags       []string // a reference field: the reason copies must be deep enough
}

func cloneItem(it Item) Item {
	it.Tags = slices.Clone(it.Tags)
	return it
}

// Cart is an immutable shopping cart. The zero value is an empty cart.
type Cart struct {
	owner string
	items []Item // never modified in place, never exposed
}

// New returns a cart for owner holding (copies of) items.
func New(owner string, items ...Item) Cart {
	return Cart{owner: owner}.Add(items...)
}

// Owner returns the owner of the cart.
func (c Cart) Owner() string { return c.owner }

// WithOwner returns a copy of c with a different owner.
// The items are shared with c: they are immutable, so that is safe and free.
func (c Cart) WithOwner(owner string) Cart {
	c.owner = owner // c is a copy: this does not touch the caller's cart
	return c
}

// Add returns a new cart holding the items of c followed by add.
//
// It performs ONE copy however many items are added: prefer Add(a, b, c) to
// three chained calls. The items in add are cloned, so the caller can keep
// modifying them afterwards.
func (c Cart) Add(add ...Item) Cart {
	items := make([]Item, len(c.items), len(c.items)+len(add))
	copy(items, c.items) // shallow: existing items are immutable and unreachable by callers
	for _, it := range add {
		items = append(items, cloneItem(it))
	}
	return Cart{owner: c.owner, items: items}
}

// Remove returns a new cart without the items whose SKU matches.
func (c Cart) Remove(sku string) Cart {
	items := make([]Item, 0, len(c.items))
	for _, it := range c.items {
		if it.SKU != sku {
			items = append(items, it)
		}
	}
	return Cart{owner: c.owner, items: items}
}

// Items returns a deep copy of the items: modifying it never affects the cart.
func (c Cart) Items() []Item {
	out := make([]Item, len(c.items))
	for i, it := range c.items {
		out[i] = cloneItem(it)
	}
	return out
}

// Len returns the number of items.
func (c Cart) Len() int { return len(c.items) }

// Total returns the total price in cents.
func (c Cart) Total() int {
	total := 0
	for _, it := range c.items {
		total += it.Qty * it.PriceCents
	}
	return total
}

// Shared lets many goroutines read the current version of a Cart without
// locks, while writers publish new versions.
//
// Readers get an immutable snapshot, so they never see a half-updated cart.
// Writers use optimistic concurrency: that is only safe because versions are
// immutable and the update function is a pure Cart -> Cart transformation.
//
// The zero value holds an empty Cart and is ready to use.
type Shared struct {
	p atomic.Pointer[Cart]
}

// Load returns the current version.
func (s *Shared) Load() Cart {
	if c := s.p.Load(); c != nil {
		return *c
	}
	return Cart{}
}

// Update replaces the current version with f(current) and returns it.
//
// If another goroutine publishes a version in the meantime, f is called again
// on the new one: f must therefore be PURE (no side effects, no shared state).
// Under heavy write contention each retry repeats the copy; if that is your
// workload, a mutex is the better tool.
func (s *Shared) Update(f func(Cart) Cart) Cart {
	for {
		old := s.p.Load()
		var base Cart
		if old != nil {
			base = *old
		}
		next := f(base)
		if s.p.CompareAndSwap(old, &next) {
			return next
		}
	}
}
