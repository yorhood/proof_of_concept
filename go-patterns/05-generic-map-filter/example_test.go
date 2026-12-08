package slicefn_test

import (
	"fmt"
	"strconv"

	slicefn "github.com/yorhood/go-patterns/05-generic-map-filter"
)

type User struct {
	Name   string
	Email  string
	Active bool
}

func isActive(u User) bool  { return u.Active }
func emailOf(u User) string { return u.Email }

var users = []User{
	{"Ada", "ada@example.com", true},
	{"Bob", "bob@example.com", false},
	{"Cy", "cy@example.com", true},
}

// Declarative and typed: []User -> []User -> []string, checked at every step.
func Example() {
	emails := slicefn.Map(slicefn.Filter(users, isActive), emailOf)
	fmt.Println(emails)

	// Output:
	// [ada@example.com cy@example.com]
}

// Type parameters are inferred: an existing function can be passed as is.
func Example_inference() {
	labels := slicefn.Map([]int{1, 2, 3}, strconv.Itoa)
	fmt.Printf("%q\n", labels)

	// Output:
	// ["1" "2" "3"]
}

// FilterMap does both in one pass: one slice allocated instead of two.
func Example_filterMap() {
	emails := slicefn.FilterMap(users, func(u User) (string, bool) {
		return u.Email, u.Active
	})
	fmt.Println(emails)

	// Output:
	// [ada@example.com cy@example.com]
}

// For fallible transformations, MapErr stops at the first error.
func Example_mapErr() {
	_, err := slicefn.MapErr([]string{"1", "2", "x", "4"}, strconv.Atoi)
	fmt.Println(err)

	// Output:
	// slicefn: element 2: strconv.Atoi: parsing "x": invalid syntax
}
