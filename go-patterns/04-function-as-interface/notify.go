// Package notify demonstrates the Function-as-Interface pattern.
//
// A single-method interface can be satisfied by a plain function: declare a
// function type with the same signature and give it a method that calls
// itself. This is exactly what net/http does with http.Handler and
// http.HandlerFunc.
//
// The payoff is in tests (a closure replaces a hand-written mock struct) and
// in composition (small decorators are just functions).
//
// A real I/O notifier would take a context.Context; it is left out here to
// keep the pattern visible. The adapter works identically with it.
package notify

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

var (
	// ErrNilFunc is returned when a nil NotifierFunc is used.
	ErrNilFunc = errors.New("notify: nil NotifierFunc")

	// ErrInvalidEmail is returned by Register for an address without "@".
	ErrInvalidEmail = errors.New("notify: invalid email address")
)

// Notifier sends a message to a recipient.
//
// The interface is declared where it is consumed and has a single method:
// that is what makes the function adapter possible.
type Notifier interface {
	Notify(to, msg string) error
}

// NotifierFunc adapts an ordinary function to the Notifier interface.
type NotifierFunc func(to, msg string) error

// Notify calls f. A nil NotifierFunc returns ErrNilFunc instead of panicking.
func (f NotifierFunc) Notify(to, msg string) error {
	if f == nil {
		return ErrNilFunc
	}
	return f(to, msg)
}

// Compile-time checks: both a func type and a struct satisfy Notifier.
var (
	_ Notifier = NotifierFunc(nil)
	_ Notifier = ConsoleNotifier{}
)

// ConsoleNotifier writes each notification as one line to W.
//
// It is a struct because a real implementation holds state (here, a writer):
// the function adapter is not meant to replace those.
type ConsoleNotifier struct {
	W io.Writer
}

// Notify writes "to=<to> msg=<quoted msg>" followed by a newline.
func (c ConsoleNotifier) Notify(to, msg string) error {
	_, err := fmt.Fprintf(c.W, "to=%s msg=%q\n", to, msg)
	return err
}

// Multi fans a notification out to every notifier, in order.
//
// Every notifier is attempted even if an earlier one fails; the failures are
// combined with errors.Join. Nil notifiers are skipped.
//
// Note that Multi is itself written as a NotifierFunc: with the adapter,
// decorators and combinators are just functions.
func Multi(ns ...Notifier) Notifier {
	return NotifierFunc(func(to, msg string) error {
		var errs []error
		for _, n := range ns {
			if n == nil {
				continue
			}
			if err := n.Notify(to, msg); err != nil {
				errs = append(errs, err)
			}
		}
		return errors.Join(errs...)
	})
}

// Registrar registers users and welcomes them with a notification.
type Registrar struct {
	notifier Notifier
}

// NewRegistrar returns a Registrar that welcomes users through n.
// n must not be nil.
func NewRegistrar(n Notifier) *Registrar {
	return &Registrar{notifier: n}
}

// Register validates email and sends a welcome notification.
//
// The email check is deliberately naive: this is a demo of the pattern.
func (r *Registrar) Register(email string) error {
	if !strings.Contains(email, "@") {
		return fmt.Errorf("%w: %q", ErrInvalidEmail, email)
	}
	if err := r.notifier.Notify(email, "Welcome aboard!"); err != nil {
		return fmt.Errorf("notify %s: %w", email, err)
	}
	return nil
}
