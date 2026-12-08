package server_test

import (
	"errors"
	"fmt"
	"time"

	server "github.com/yorhood/go-patterns/02-functional-options"
)

// Required argument first, then only the options you care about.
func Example() {
	s, _ := server.New(":8080",
		server.WithTimeout(5*time.Second),
		server.WithMaxConns(50),
	)
	fmt.Println(s.Addr(), s.Timeout(), s.MaxConns())

	// Output:
	// :8080 5s 50
}

// With no option at all, the defaults apply. This call keeps compiling when
// new options are added to the package: that is the whole point.
func Example_defaults() {
	s, _ := server.New(":8080")
	fmt.Println(s.Addr(), s.Timeout(), s.MaxConns())

	// Output:
	// :8080 30s 100
}

// Options validate themselves, and the error identity is preserved.
func Example_validation() {
	_, err := server.New(":8080", server.WithTimeout(-time.Second))
	fmt.Println(err)
	fmt.Println(errors.Is(err, server.ErrInvalidOption))

	// Output:
	// server: invalid option: timeout must be positive, got -1s
	// true
}

// Options are plain values, so presets are just slices you can share.
func Example_presets() {
	test := []server.Option{
		server.WithTimeout(time.Second),
		server.WithMaxConns(2),
	}

	s, _ := server.New(":0", test...)
	fmt.Println(s.Timeout(), s.MaxConns())

	// A preset can still be overridden: the last option wins.
	s, _ = server.New(":0", append(test, server.WithMaxConns(8))...)
	fmt.Println(s.Timeout(), s.MaxConns())

	// Output:
	// 1s 2
	// 1s 8
}
