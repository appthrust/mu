// Package mur provides type-changing utility functions for `Result[T]`.
// These functions enable transformations where the Ok type changes (T→U),
// which cannot be expressed as methods due to Go's type system limitations.
package mur

import "github.com/appthrust/mu"

// MapTo applies a function to an [Ok] value, transforming T to U.
// If the `Result[T]` is an [Err], it returns `Err[U]` with the same error.
// For type-changing transformations (T→U), use this instead of `Result.Map`. See package docs for details.
func MapTo[T any, U any](r mu.Result[T], f func(T) U) mu.Result[U] {
	if val, ok := r.Unwrap(); ok {
		return mu.Ok(f(val))
	}
	err, _ := r.UnwrapErr()
	return mu.Err[U](err)
}

// FlatMapTo applies a function to an [Ok] value, transforming T to U.
// If the `Result[T]` is an [Err], it returns `Err[U]` with the same error.
// For type-changing transformations (T→U), use this instead of `Result.FlatMap`. See package docs for details.
func FlatMapTo[T any, U any](r mu.Result[T], f func(T) mu.Result[U]) mu.Result[U] {
	if val, ok := r.Unwrap(); ok {
		return f(val)
	}
	err, _ := r.UnwrapErr()
	return mu.Err[U](err)
}

// Fold applies pattern matching functions to a `Result[T]`, returning U.
// Calls onOk for [Ok] values, onErr for [Err] values.
// For type-changing pattern matching (T→U), use this instead of method-based folding. See package docs for details.
func Fold[T any, U any](r mu.Result[T], onOk func(T) U, onErr func(error) U) U {
	if val, ok := r.Unwrap(); ok {
		return onOk(val)
	}
	err, _ := r.UnwrapErr()
	return onErr(err)
}

// From converts a result-error pair (commonly used in Go) into a `Result[T]`.
// If err is nil, it returns `Ok(value)`. If err is non-nil, it returns `Err(err)`.
func From[T any](value T, err error) mu.Result[T] {
	if err != nil {
		return mu.Err[T](err)
	}
	return mu.Ok(value)
}
