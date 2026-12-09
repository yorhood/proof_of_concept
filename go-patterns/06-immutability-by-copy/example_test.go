package cart_test

import (
	"fmt"

	cart "github.com/yorhood/go-patterns/06-immutability-by-copy"
)

// Every change returns a new version. The old ones stay valid and unchanged.
func Example() {
	v1 := cart.New("ada", cart.Item{SKU: "book", Qty: 1, PriceCents: 1500})
	v2 := v1.Add(cart.Item{SKU: "pen", Qty: 2, PriceCents: 200})
	v3 := v1.Add(cart.Item{SKU: "mug", Qty: 1, PriceCents: 900})

	fmt.Println("v1:", v1.Len(), "items,", v1.Total(), "cents")
	fmt.Println("v2:", v2.Len(), "items,", v2.Total(), "cents")
	fmt.Println("v3:", v3.Len(), "items,", v3.Total(), "cents")

	// Output:
	// v1: 1 items, 1500 cents
	// v2: 2 items, 1900 cents
	// v3: 2 items, 2400 cents
}

// Readers take a snapshot with Load; writers publish a new version with Update.
// No lock, and a snapshot never changes under the reader's feet.
func Example_snapshot() {
	var shared cart.Shared
	shared.Update(func(c cart.Cart) cart.Cart {
		return c.Add(cart.Item{SKU: "book", Qty: 1, PriceCents: 1500})
	})

	snapshot := shared.Load() // an immutable version

	shared.Update(func(c cart.Cart) cart.Cart {
		return c.Add(cart.Item{SKU: "pen", Qty: 1, PriceCents: 200})
	})

	fmt.Println("snapshot:", snapshot.Len(), "item")
	fmt.Println("current: ", shared.Load().Len(), "items")

	// Output:
	// snapshot: 1 item
	// current:  2 items
}

// Adding many items: one call, one copy.
func Example_batch() {
	c := cart.New("ada").Add(
		cart.Item{SKU: "a", Qty: 1, PriceCents: 100},
		cart.Item{SKU: "b", Qty: 1, PriceCents: 100},
		cart.Item{SKU: "c", Qty: 1, PriceCents: 100},
	)
	fmt.Println(c.Len(), c.Total())

	// Output:
	// 3 300
}
