// Package middleware demonstrates the Higher-Order Middleware pattern.
//
// A middleware is a function that takes a handler and returns a new handler:
//
//	func(http.Handler) http.Handler
//
// It wraps the next handler, does something before and/or after it, and calls
// it (or not). Cross-cutting concerns (logging, auth, panic recovery...) are
// written once and stacked like the layers of an onion.
//
// This is the de facto standard signature: it works with net/http and with
// the routers and libraries built on top of it.
package middleware

import "net/http"

// Middleware wraps a handler with additional behavior.
type Middleware func(http.Handler) http.Handler

// Chain wraps h with the given middlewares.
//
// The FIRST middleware listed is the OUTERMOST layer: it runs first on the way
// in and last on the way out. So Chain(h, A, B, C) behaves like A(B(C(h))).
// Nil middlewares are ignored.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		if mws[i] == nil {
			continue
		}
		h = mws[i](h)
	}
	return h
}
