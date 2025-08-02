// Package mu provides functional programming primitives for Go, including
// Option, Result, and Either types for safe and expressive error handling
// and data manipulation.
//
// The package offers three main abstractions:
//
//   - [Option]: Represents optional values, avoiding nil pointer issues
//   - [Either]: Represents a disjoint union of two possible value types
//   - [Result]: Represents operations that may succeed or fail with an error
//
// Each type comes with a rich set of methods for functional composition,
// transformation, and safe value extraction. The types implement standard
// Go interfaces for JSON marshaling, SQL scanning, and string representation.
//
// Example usage:
//
//	// Option example
//	opt := Some(42)
//	doubled := opt.Map(func(x int) int { return x * 2 })
//	fmt.Println(doubled.OrZero()) // 84
//
//	// Result example
//	result := Try(func() (int, error) {
//		return strconv.Atoi("123")
//	})
//	fmt.Println(result.OrZero()) // 123
//
//	// Either example
//	either := Right[string, int](42)
//	doubled := either.MapRight(func(x int) int { return x * 2 })
//	fmt.Println(doubled.RightOrPanic()) // 84
//
// # Design Patterns and Go Generics Limitations
//
// This library follows a specific design pattern to work around Go's generics
// limitations while providing both ergonomic and powerful APIs.
//
// ## Method vs Function Distinction
//
// Due to Go's language specification, methods cannot have additional type parameters
// beyond those defined on the receiver type. This means we cannot write:
//
//	func (o Option[T]) Map[U any](f func(T) U) Option[U]  // ❌ Not allowed
//
// Instead, methods in this library are endomorphisms (same type in, same type out):
//
//	func (o Option[T]) Map(f func(T) T) Option[T]         // ✅ Allowed
//
// For type-changing transformations, we provide standalone functions:
//
//	func MapOptionTo[T, U any](o Option[T], f func(T) U) Option[U]  // ✅ Allowed
//
// ## Usage Guidelines
//
// Use methods when:
//   - Transforming a value while keeping the same type (e.g., `x * 2` for int)
//   - Chaining operations fluently: `opt.Map(f1).Filter(p).Map(f2)`
//
// Use standalone functions when:
//   - Converting between different types (e.g., int to string)
//   - You need the additional type parameter flexibility
//
// Example:
//
//	// Method: int → int transformation
//	opt := Some(42)
//	doubled := opt.Map(func(x int) int { return x * 2 })
//
//	// Function: int → string transformation
//	opt := Some(42)
//	str := MapOptionTo(opt, func(x int) string { return fmt.Sprintf("%d", x) })
//
// For more details on this limitation, see:
// https://github.com/golang/go/issues/49085
package mu
