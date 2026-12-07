package result_test

import (
	"errors"
	"fmt"
)

// A pipeline with three fallible steps and one pure step, written without
// a single "if err != nil". The first error short-circuits the rest.
func Example() {
	receipt, err := processResult("3").Get()
	fmt.Println(receipt, err)

	// Output:
	// {3 5997} <nil>
}

// Each failure keeps its identity, so errors.Is and errors.As still work.
func Example_errors() {
	for _, raw := range []string{"abc", "500", "80"} {
		_, err := processResult(raw).Get()
		fmt.Printf("%-4s -> %v | out of range: %t | out of stock: %t\n",
			raw, err, errors.Is(err, ErrOutOfRange), errors.Is(err, ErrOutOfStock))
	}

	// Output:
	// abc  -> strconv.Atoi: parsing "abc": invalid syntax | out of range: false | out of stock: false
	// 500  -> quantity must be between 1 and 100 | out of range: true | out of stock: false
	// 80   -> not enough stock | out of range: false | out of stock: true
}

// At the API boundary, convert back to the idiomatic (T, error).
func Example_boundary() {
	// Public API stays idiomatic Go...
	handle := func(raw string) (Receipt, error) {
		return processResult(raw).Get()
	}

	// ...so callers never need to know Result[T] exists.
	receipt, err := handle("2")
	fmt.Println(receipt, err)

	// Output:
	// {2 3998} <nil>
}
