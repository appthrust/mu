// Package muo provides type-changing utility functions for `Option[T]`.
// These functions enable transformations where the contained type changes (T→U),
// which cannot be expressed as methods due to Go's type system limitations.
package muo

import "github.com/appthrust/mu"

// MapTo applies the function f to the contained value of `Option[T]` if it exists,
// returning `Option[U]`. If the option is [None], it returns None[U].
// This enables type-changing transformations (T→U). See package docs for details.
func MapTo[T any, U any](o mu.Option[T], f func(T) U) mu.Option[U] {
	if val, ok := o.Unwrap(); ok {
		return mu.Some(f(val))
	}
	return mu.None[U]()
}

// FlatMapTo applies the function f to the contained value of `Option[T]` if it exists,
// where f returns `Option[U]`. If the option is [None], it returns None[U].
// This enables type-changing chain operations (T→U). See package docs for details.
func FlatMapTo[T any, U any](o mu.Option[T], f func(T) mu.Option[U]) mu.Option[U] {
	if val, ok := o.Unwrap(); ok {
		return f(val)
	}
	return mu.None[U]()
}

// Fold applies the function f to the contained value of `Option[T]` if it exists,
// returning U. If the option is [None], it returns the result of the onNone function.
// This enables type-changing pattern matching (T→U). See package docs for details.
func Fold[T any, U any](o mu.Option[T], onSome func(T) U, onNone func() U) U {
	if val, ok := o.Unwrap(); ok {
		return onSome(val)
	}
	return onNone()
}

// FromSlice converts a first element of a slice to an `Option[T]`.
// If the slice is empty, it returns [None].
// If the slice is not empty, it returns `Some(value)`.
func FromSlice[T any](s []T) mu.Option[T] {
	return FromSliceN(s, 0)
}

// FromSliceN converts a n-th element of a slice to an `Option[T]`.
// If the slice is empty, it returns [None].
// If the slice is not empty, it returns `Some(value)`.
func FromSliceN[T any](s []T, n int) mu.Option[T] {
	if n < 0 || n >= len(s) {
		return mu.None[T]()
	}
	return mu.Some(s[n])
}

// FromMap converts a value from a map to an `Option[V]`.
// If the key is not found, it returns [None].
// If the key is found, it returns `Some(value)`.
func FromMap[K comparable, V any](m map[K]V, k K) mu.Option[V] {
	v, ok := m[k]
	return From(v, ok)
}

// From converts a value to an `Option[T]`.
// If some is true, it returns `Some(value)`.
// If some is false, it returns [None].
func From[T any](value T, some bool) mu.Option[T] {
	if some {
		return mu.Some(value)
	}
	return mu.None[T]()
}
