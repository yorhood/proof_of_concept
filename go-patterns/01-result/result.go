// Package result provides a minimal generic Result[T] type for chaining
// fallible operations without a staircase of "if err != nil" checks.
//
// It is meant to be used INSIDE a pipeline of several fallible steps.
// At API boundaries, convert back to the idiomatic (T, error) with Get.
//
// Go methods cannot declare their own type parameters, so steps that change
// the value type (T -> U) are package-level functions (AndThen, Map)
// rather than methods.
package result

import "errors"

// ErrNilError is returned by a Result built with Err(nil), so that a failure
// can never silently turn into a success with a zero value.
var ErrNilError = errors.New("result: Err called with a nil error")

// Result holds either a value of type T or an error, never both.
//
// The zero value is a successful Result holding the zero value of T.
type Result[T any] struct {
	val T
	err error
}

// Ok returns a successful Result holding v.
func Ok[T any](v T) Result[T] {
	return Result[T]{val: v}
}

// Err returns a failed Result holding err.
// A nil err is replaced by ErrNilError.
func Err[T any](err error) Result[T] {
	if err == nil {
		err = ErrNilError
	}
	return Result[T]{err: err}
}

// Of lifts an idiomatic (T, error) pair into a Result[T].
// It accepts a multi-value call directly: result.Of(strconv.Atoi(s)).
func Of[T any](v T, err error) Result[T] {
	if err != nil {
		return Err[T](err)
	}
	return Ok(v)
}

// IsOk reports whether r holds a value (no error).
func (r Result[T]) IsOk() bool {
	return r.err == nil
}

// Get converts r back to the idiomatic (T, error) pair.
// Use it at API boundaries.
func (r Result[T]) Get() (T, error) {
	return r.val, r.err
}

// OrElse returns the value of r, or fallback if r holds an error.
func (r Result[T]) OrElse(fallback T) T {
	if r.err != nil {
		return fallback
	}
	return r.val
}

// AndThen applies the fallible function f to the value of r.
// If r already holds an error, f is NOT called and the error is propagated.
func AndThen[T, U any](r Result[T], f func(T) (U, error)) Result[U] {
	if r.err != nil {
		return Err[U](r.err)
	}
	return Of(f(r.val))
}

// Map applies the infallible function f to the value of r.
// If r holds an error, f is NOT called and the error is propagated.
func Map[T, U any](r Result[T], f func(T) U) Result[U] {
	if r.err != nil {
		return Err[U](r.err)
	}
	return Ok(f(r.val))
}
