package cart

import "testing"

// TestWhyAddAlwaysCopies documents the trap behind rule 2.
//
// Appending to a slice that has spare capacity writes into the SHARED backing
// array. Two "new versions" derived from the same base then overwrite each
// other. This is a demonstration of the bug, not a behavior to rely on.
func TestWhyAddAlwaysCopies(t *testing.T) {
	spare := make([]Item, 2, 4) // len 2, cap 4: common after any append
	x, y := Item{SKU: "x"}, Item{SKU: "y"}

	// The naive "immutable" Add: append to the existing slice.
	naiveLeft := append(spare, x)
	naiveRight := append(spare, y)
	if naiveLeft[2].SKU != "y" {
		t.Fatalf("expected the naive version to be corrupted, got %q", naiveLeft[2].SKU)
	}
	t.Log("naive append: the left version now holds y instead of x (corrupted)")

	// Cart.Add on the same underlying data: always a fresh array.
	base := Cart{items: spare}
	left, right := base.Add(x), base.Add(y)
	if left.items[2].SKU != "x" || right.items[2].SKU != "y" {
		t.Fatalf("Add corrupted a sibling: left=%q right=%q", left.items[2].SKU, right.items[2].SKU)
	}
	_ = naiveRight
}
