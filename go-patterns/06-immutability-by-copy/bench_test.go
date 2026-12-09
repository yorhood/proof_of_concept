package cart_test

import (
	"fmt"
	"testing"

	cart "github.com/yorhood/go-patterns/06-immutability-by-copy"
)

// Sinks prevent the compiler from optimizing the calls away.
var (
	sinkCart  cart.Cart
	sinkItems []cart.Item
)

func makeItems(n int) []cart.Item {
	items := make([]cart.Item, n)
	for i := range items {
		items[i] = cart.Item{SKU: "sku", Qty: 1, PriceCents: 100}
	}
	return items
}

// Cost of ONE Add grows with the size of the cart: it copies it.
func BenchmarkAddOneItem(b *testing.B) {
	extra := cart.Item{SKU: "new", Qty: 1, PriceCents: 100}
	for _, size := range []int{10, 1_000, 100_000} {
		base := cart.New("ada", makeItems(size)...)
		b.Run(fmt.Sprintf("cart-of-%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				sinkCart = base.Add(extra)
			}
		})
	}
}

// Building a cart of 5,000 items three ways.
func BenchmarkBuild5000Items(b *testing.B) {
	const n = 5_000
	items := makeItems(n)

	b.Run("mutable-append", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var out []cart.Item
			for _, it := range items {
				out = append(out, it)
			}
			sinkItems = out
		}
	})

	b.Run("Add-one-by-one", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			c := cart.New("ada")
			for _, it := range items {
				c = c.Add(it)
			}
			sinkCart = c
		}
	})

	b.Run("Add-all-at-once", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			sinkCart = cart.New("ada").Add(items...)
		}
	})
}

// Reading from a Shared snapshot, with and without writers around.
func BenchmarkSharedLoad(b *testing.B) {
	var s cart.Shared
	s.Update(func(c cart.Cart) cart.Cart { return c.Add(makeItems(100)...) })

	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			sinkCart = s.Load()
		}
	})
}

// Cost of passing a large struct by value instead of by pointer.
type big512 struct{ data [512]byte }
type big4k struct{ data [4096]byte }
type big64k struct{ data [65536]byte }

var sinkByte byte

//go:noinline
func readBig512(v big512) byte { return v.data[0] }

//go:noinline
func readBig512Ptr(v *big512) byte { return v.data[0] }

//go:noinline
func readBig4k(v big4k) byte { return v.data[0] }

//go:noinline
func readBig4kPtr(v *big4k) byte { return v.data[0] }

//go:noinline
func readBig64k(v big64k) byte { return v.data[0] }

//go:noinline
func readBig64kPtr(v *big64k) byte { return v.data[0] }

func BenchmarkPassStruct(b *testing.B) {
	var s512 big512
	var s4k big4k
	var s64k big64k

	b.Run("512B/by-value", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkByte = readBig512(s512)
		}
	})
	b.Run("512B/by-pointer", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkByte = readBig512Ptr(&s512)
		}
	})
	b.Run("4KB/by-value", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkByte = readBig4k(s4k)
		}
	})
	b.Run("4KB/by-pointer", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkByte = readBig4kPtr(&s4k)
		}
	})
	b.Run("64KB/by-value", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkByte = readBig64k(s64k)
		}
	})
	b.Run("64KB/by-pointer", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			sinkByte = readBig64kPtr(&s64k)
		}
	})
}
