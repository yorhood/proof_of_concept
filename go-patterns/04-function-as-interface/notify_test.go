package notify_test

import (
	"bytes"
	"errors"
	"testing"

	notify "github.com/yorhood/go-patterns/04-function-as-interface"
)

var errBoom = errors.New("boom")

func TestRegisterSendsOneWelcomeMessage(t *testing.T) {
	type call struct{ to, msg string }
	var calls []call

	r := notify.NewRegistrar(notify.NotifierFunc(func(to, msg string) error {
		calls = append(calls, call{to, msg})
		return nil
	}))

	if err := r.Register("a@example.com"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []call{{"a@example.com", "Welcome aboard!"}}
	if len(calls) != 1 || calls[0] != want[0] {
		t.Fatalf("calls = %v, want %v", calls, want)
	}
}

// Each test brings its own behavior: no shared mock to extend.
func TestRegisterRejectsInvalidEmailWithoutNotifying(t *testing.T) {
	r := notify.NewRegistrar(notify.NotifierFunc(func(to, msg string) error {
		t.Error("the notifier must not be called for an invalid email")
		return nil
	}))

	err := r.Register("not-an-email")
	if !errors.Is(err, notify.ErrInvalidEmail) {
		t.Fatalf("err = %v, want ErrInvalidEmail", err)
	}
}

func TestRegisterWrapsTheNotifierError(t *testing.T) {
	r := notify.NewRegistrar(notify.NotifierFunc(func(to, msg string) error {
		return errBoom
	}))

	err := r.Register("a@example.com")
	if !errors.Is(err, errBoom) {
		t.Fatalf("err = %v, want it to wrap errBoom", err)
	}
}

func TestNilNotifierFuncReturnsAnErrorInsteadOfPanicking(t *testing.T) {
	var f notify.NotifierFunc

	if err := f.Notify("a@example.com", "hi"); !errors.Is(err, notify.ErrNilFunc) {
		t.Fatalf("err = %v, want ErrNilFunc", err)
	}

	// Also when it travels through the interface.
	r := notify.NewRegistrar(f)
	if err := r.Register("a@example.com"); !errors.Is(err, notify.ErrNilFunc) {
		t.Fatalf("err = %v, want ErrNilFunc", err)
	}
}

func TestConsoleNotifierWritesOneLine(t *testing.T) {
	var buf bytes.Buffer
	var n notify.Notifier = notify.ConsoleNotifier{W: &buf}

	if err := n.Notify("a@example.com", "hello"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "to=a@example.com msg=\"hello\"\n"
	if buf.String() != want {
		t.Fatalf("output = %q, want %q", buf.String(), want)
	}
}

func TestMultiCallsEveryNotifierInOrder(t *testing.T) {
	var order []string
	record := func(name string) notify.Notifier {
		return notify.NotifierFunc(func(to, msg string) error {
			order = append(order, name)
			return nil
		})
	}

	err := notify.Multi(record("a"), record("b"), record("c")).Notify("x@y.z", "hi")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := len(order); got != 3 || order[0] != "a" || order[1] != "b" || order[2] != "c" {
		t.Fatalf("order = %v, want [a b c]", order)
	}
}

func TestMultiAttemptsAllAndJoinsTheErrors(t *testing.T) {
	errA, errC := errors.New("a failed"), errors.New("c failed")
	calls := 0
	ok := notify.NotifierFunc(func(to, msg string) error { calls++; return nil })
	failWith := func(err error) notify.Notifier {
		return notify.NotifierFunc(func(to, msg string) error { calls++; return err })
	}

	err := notify.Multi(failWith(errA), ok, failWith(errC)).Notify("x@y.z", "hi")

	if calls != 3 {
		t.Fatalf("calls = %d, want 3 (a failure must not stop the others)", calls)
	}
	if !errors.Is(err, errA) || !errors.Is(err, errC) {
		t.Fatalf("err = %v, want it to join errA and errC", err)
	}
}

func TestMultiSkipsNilNotifiers(t *testing.T) {
	calls := 0
	n := notify.NotifierFunc(func(to, msg string) error { calls++; return nil })

	if err := notify.Multi(nil, n, nil).Notify("x@y.z", "hi"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
}

func TestMultiWithNoNotifierSucceeds(t *testing.T) {
	if err := notify.Multi().Notify("x@y.z", "hi"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
