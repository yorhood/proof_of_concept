package cart_test

import (
	"reflect"
	"sync"
	"testing"

	cart "github.com/yorhood/go-patterns/06-immutability-by-copy"
)

func item(sku string) cart.Item {
	return cart.Item{SKU: sku, Qty: 1, PriceCents: 100}
}

func skus(c cart.Cart) []string {
	var out []string
	for _, it := range c.Items() {
		out = append(out, it.SKU)
	}
	return out
}

func TestAddReturnsANewCartAndLeavesTheOriginalUntouched(t *testing.T) {
	c1 := cart.New("ada", item("a"))
	c2 := c1.Add(item("b"))

	if got := skus(c1); !reflect.DeepEqual(got, []string{"a"}) {
		t.Fatalf("original changed: %v", got)
	}
	if got := skus(c2); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("new version = %v, want [a b]", got)
	}
}

// Two versions derived from the same cart must not interfere.
func TestSiblingVersionsDoNotInterfere(t *testing.T) {
	base := cart.New("ada", item("a"), item("b"))

	left := base.Add(item("x"))
	right := base.Add(item("y"))

	if got := skus(left); !reflect.DeepEqual(got, []string{"a", "b", "x"}) {
		t.Fatalf("left = %v, want [a b x]", got)
	}
	if got := skus(right); !reflect.DeepEqual(got, []string{"a", "b", "y"}) {
		t.Fatalf("right = %v, want [a b y]", got)
	}
	if got := skus(base); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("base = %v, want [a b]", got)
	}
}

func TestAddSeveralItemsAtOnce(t *testing.T) {
	c := cart.New("ada").Add(item("a"), item("b"), item("c"))
	if got := skus(c); !reflect.DeepEqual(got, []string{"a", "b", "c"}) {
		t.Fatalf("got %v, want [a b c]", got)
	}
}

func TestRemove(t *testing.T) {
	c1 := cart.New("ada", item("a"), item("b"), item("a"))
	c2 := c1.Remove("a")

	if got := skus(c2); !reflect.DeepEqual(got, []string{"b"}) {
		t.Fatalf("after Remove = %v, want [b]", got)
	}
	if c1.Len() != 3 {
		t.Fatalf("original has %d items, want 3", c1.Len())
	}
}

func TestWithOwnerKeepsTheItemsAndTheOriginal(t *testing.T) {
	c1 := cart.New("ada", item("a"))
	c2 := c1.WithOwner("bob")

	if c1.Owner() != "ada" || c2.Owner() != "bob" {
		t.Fatalf("owners = %q, %q; want ada, bob", c1.Owner(), c2.Owner())
	}
	if got := skus(c2); !reflect.DeepEqual(got, []string{"a"}) {
		t.Fatalf("items = %v, want [a]", got)
	}
}

func TestTotal(t *testing.T) {
	c := cart.New("ada",
		cart.Item{SKU: "a", Qty: 2, PriceCents: 150},
		cart.Item{SKU: "b", Qty: 1, PriceCents: 999},
	)
	if got := c.Total(); got != 1299 {
		t.Fatalf("Total() = %d, want 1299", got)
	}
}

func TestZeroValueIsAnEmptyUsableCart(t *testing.T) {
	var c cart.Cart
	if c.Len() != 0 || c.Total() != 0 {
		t.Fatalf("zero cart = (%d items, %d cents), want empty", c.Len(), c.Total())
	}
	if got := skus(c.Add(item("a"))); !reflect.DeepEqual(got, []string{"a"}) {
		t.Fatalf("got %v, want [a]", got)
	}
}

// Rule 3, outgoing: what Items returns is a deep copy.
func TestItemsReturnsADeepCopy(t *testing.T) {
	c := cart.New("ada", cart.Item{SKU: "a", Qty: 1, Tags: []string{"gift"}})

	out := c.Items()
	out[0].SKU = "hacked"
	out[0].Tags[0] = "hacked"

	again := c.Items()
	if again[0].SKU != "a" || again[0].Tags[0] != "gift" {
		t.Fatalf("the cart was modified through Items(): %+v", again[0])
	}
}

// Rule 3, incoming: the caller keeps no handle on the stored data.
func TestAddClonesTheCallersData(t *testing.T) {
	tags := []string{"gift"}
	c := cart.New("ada", cart.Item{SKU: "a", Tags: tags})

	tags[0] = "hacked" // the caller keeps using its own slice

	if got := c.Items()[0].Tags[0]; got != "gift" {
		t.Fatalf("tag = %q, want gift: the caller's slice leaked into the cart", got)
	}
}

// Shared must never lose an update, however many goroutines write.
func TestSharedUpdateLosesNoUpdates(t *testing.T) {
	const writers, perWriter = 8, 200

	var s cart.Shared
	var wg sync.WaitGroup
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < perWriter; i++ {
				s.Update(func(c cart.Cart) cart.Cart { return c.Add(item("x")) })
			}
		}()
	}
	wg.Wait()

	if got, want := s.Load().Len(), writers*perWriter; got != want {
		t.Fatalf("Len() = %d, want %d: updates were lost", got, want)
	}
}

// Readers always see a complete, consistent version, never a half-written one.
// Every item costs 1 cent, so a consistent snapshot has Total() == Len().
func TestSharedReadersSeeConsistentSnapshots(t *testing.T) {
	var s cart.Shared
	unit := cart.Item{SKU: "x", Qty: 1, PriceCents: 1}

	done := make(chan struct{})
	var wg sync.WaitGroup

	for r := 0; r < 4; r++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-done:
					return
				default:
					snap := s.Load()
					if snap.Total() != snap.Len() {
						t.Errorf("inconsistent snapshot: %d items, %d cents", snap.Len(), snap.Total())
						return
					}
				}
			}
		}()
	}

	for i := 0; i < 500; i++ {
		s.Update(func(c cart.Cart) cart.Cart { return c.Add(unit) })
	}
	close(done)
	wg.Wait()
}

func TestSharedZeroValueIsUsable(t *testing.T) {
	var s cart.Shared
	if s.Load().Len() != 0 {
		t.Fatal("a zero Shared must hold an empty cart")
	}
	got := s.Update(func(c cart.Cart) cart.Cart { return c.Add(item("a")) })
	if got.Len() != 1 || s.Load().Len() != 1 {
		t.Fatalf("Update returned %d items, Load sees %d; want 1 and 1", got.Len(), s.Load().Len())
	}
}
