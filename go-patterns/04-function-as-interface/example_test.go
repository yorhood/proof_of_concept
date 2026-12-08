package notify_test

import (
	"fmt"
	"os"

	notify "github.com/yorhood/go-patterns/04-function-as-interface"
)

// In production, a struct that holds state implements the interface.
func Example() {
	r := notify.NewRegistrar(notify.ConsoleNotifier{W: os.Stdout})
	_ = r.Register("ada@example.com")

	// Output:
	// to=ada@example.com msg="Welcome aboard!"
}

// In a test, a closure is the test double: the behavior sits right next to
// the assertions.
func Example_testDouble() {
	var sent []string
	r := notify.NewRegistrar(notify.NotifierFunc(func(to, msg string) error {
		sent = append(sent, to)
		return nil
	}))

	_ = r.Register("ada@example.com")
	_ = r.Register("grace@example.com")

	fmt.Println(sent)

	// Output:
	// [ada@example.com grace@example.com]
}

// Simulating a failure is one line, no new field on a shared mock.
func Example_failure() {
	r := notify.NewRegistrar(notify.NotifierFunc(func(to, msg string) error {
		return fmt.Errorf("smtp: connection refused")
	}))

	fmt.Println(r.Register("ada@example.com"))

	// Output:
	// notify ada@example.com: smtp: connection refused
}

// With the adapter, combinators are just functions.
func Example_multi() {
	console := notify.ConsoleNotifier{W: os.Stdout}
	audit := notify.NotifierFunc(func(to, msg string) error {
		fmt.Println("audit:", to)
		return nil
	})

	r := notify.NewRegistrar(notify.Multi(console, audit))
	_ = r.Register("ada@example.com")

	// Output:
	// to=ada@example.com msg="Welcome aboard!"
	// audit: ada@example.com
}
