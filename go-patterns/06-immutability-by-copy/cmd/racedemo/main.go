// Command racedemo shows why immutability by copy removes a class of data
// races. Run it with the race detector:
//
//	go run -race ./06-immutability-by-copy/cmd/racedemo -mode=shared   # DATA RACE
//	go run -race ./06-immutability-by-copy/cmd/racedemo -mode=copy     # clean
//
// With -mode=shared the program is deliberately wrong: it exits with status 66
// when the race detector reports a race. This is expected.
package main

import (
	"flag"
	"fmt"
	"os"
	"sync"

	cart "github.com/yorhood/go-patterns/06-immutability-by-copy"
)

const (
	writes  = 2000
	readers = 4
)

var unit = cart.Item{SKU: "x", Qty: 1, PriceCents: 1}

// sharedMutable is the classic shared, mutable state: one writer appends while
// readers iterate. Nothing synchronizes them.
type sharedMutable struct {
	items []cart.Item
}

func runShared() int {
	cartState := &sharedMutable{}
	var wg sync.WaitGroup
	total := make([]int, readers)

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < writes; i++ {
			cartState.items = append(cartState.items, unit) // write
		}
	}()

	for r := 0; r < readers; r++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < writes; i++ {
				sum := 0
				for _, it := range cartState.items { // read, concurrently
					sum += it.Qty * it.PriceCents
				}
				total[r] = sum
			}
		}()
	}

	wg.Wait()
	return len(cartState.items)
}

func runCopy() int {
	var shared cart.Shared
	var wg sync.WaitGroup
	total := make([]int, readers)

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < writes; i++ {
			shared.Update(func(c cart.Cart) cart.Cart { return c.Add(unit) }) // publish a new version
		}
	}()

	for r := 0; r < readers; r++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < writes; i++ {
				total[r] = shared.Load().Total() // read an immutable snapshot
			}
		}()
	}

	wg.Wait()
	return shared.Load().Len()
}

func main() {
	mode := flag.String("mode", "copy", "\"shared\" (racy on purpose) or \"copy\" (immutable snapshots)")
	flag.Parse()

	switch *mode {
	case "shared":
		fmt.Println("shared mutable state: items =", runShared())
	case "copy":
		fmt.Println("immutable snapshots:  items =", runCopy())
	default:
		fmt.Fprintln(os.Stderr, "unknown -mode, use shared or copy")
		os.Exit(2)
	}
}
