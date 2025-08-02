// Package mue provides type-changing utility functions for `Either[L,R]`.
// These functions enable transformations where the Left or Right type changes (L→L2, R→R2),
// which cannot be expressed as methods due to Go's type system limitations.
package mue

import "github.com/appthrust/mu"

// MapLeftTo applies a function to a [mu.Left] value, transforming L to L2.
// If the `Either[L, R]` is a [mu.Right], it returns `Right[L2, R]`.
// For type-changing transformations (L→L2), use this instead of [mu.Either.MapLeft]. See package docs for details.
func MapLeftTo[L any, R any, L2 any](e mu.Either[L, R], f func(L) L2) mu.Either[L2, R] {
	if leftVal, ok := e.UnwrapLeft(); ok {
		return mu.Left[L2, R](f(leftVal))
	}
	rightVal, _ := e.Unwrap()
	return mu.Right[L2, R](rightVal)
}

// MapTo applies a function to a [Right] value, transforming R to R2.
// If the `Either[L, R]` is a [Left], it returns `Left[L, R2]`.
// For type-changing transformations (R→R2), use this instead of `Either.Map`. See package docs for details.
func MapTo[L any, R any, R2 any](e mu.Either[L, R], f func(R) R2) mu.Either[L, R2] {
	if rightVal, ok := e.Unwrap(); ok {
		return mu.Right[L, R2](f(rightVal))
	}
	leftVal, _ := e.UnwrapLeft()
	return mu.Left[L, R2](leftVal)
}

// FlatMapLeftTo applies a function to a [Left] value, transforming L to L2.
// If the `Either[L, R]` is a [Right], it returns `Right[L2, R]`.
// For type-changing transformations (L→L2), use this instead of `Either.FlatMapLeft`. See package docs for details.
func FlatMapLeftTo[L any, R any, L2 any](e mu.Either[L, R], f func(L) mu.Either[L2, R]) mu.Either[L2, R] {
	if leftVal, ok := e.UnwrapLeft(); ok {
		return f(leftVal)
	}
	rightVal, _ := e.Unwrap()
	return mu.Right[L2, R](rightVal)
}

// FlatMapTo applies a function to a [Right] value, transforming R to R2.
// If the `Either[L, R]` is a [Left], it returns `Left[L, R2]`.
// For type-changing transformations (R→R2), use this instead of `Either.FlatMap` which only supports R→R operations. See package docs for details.
func FlatMapTo[L any, R any, R2 any](e mu.Either[L, R], f func(R) mu.Either[L, R2]) mu.Either[L, R2] {
	if rightVal, ok := e.Unwrap(); ok {
		return f(rightVal)
	}
	leftVal, _ := e.UnwrapLeft()
	return mu.Left[L, R2](leftVal)
}

// Fold applies pattern matching functions to an `Either[L, R]`, returning U.
// Calls onLeft for [Left] values, onRight for [Right] values.
// For type-changing pattern matching (L,R→U), use this instead of method-based folding. See package docs for details.
func Fold[L any, R any, U any](e mu.Either[L, R], onLeft func(L) U, onRight func(R) U) U {
	if leftVal, ok := e.UnwrapLeft(); ok {
		return onLeft(leftVal)
	}
	rightVal, _ := e.Unwrap()
	return onRight(rightVal)
}
