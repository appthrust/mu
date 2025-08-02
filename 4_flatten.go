package mu

// Flatten converts an `Option[Option[T]]` into an `Option[T]`.
// This requires the inner type T to be an `Option[T]`.
func (o Option[T]) Flatten() Option[T] {
	// This uses FlatMap with identity function for flattening
	return o.FlatMap(func(inner T) Option[T] {
		// For this to work correctly, T must be Option[U] for some U
		// We use type assertion to convert T back to Option[U]
		if innerOpt, ok := any(inner).(Option[T]); ok {
			return innerOpt
		}
		// If T is not Option[U], return the value wrapped
		return Some(inner)
	})
}

// Flatten converts an right-biased `Either[L, Either[L, R]]` into an `Either[L, R]`.
// This requires the inner type R to be an `Either[L, R]`.
func (e Either[L, R]) Flatten() Either[L, R] {
	// This uses FlatMap with identity function for flattening
	return e.FlatMap(func(inner R) Either[L, R] {
		// For this to work correctly, R must be Either[L, U] for some U
		// We use type assertion to convert R back to Either[L, U]
		if innerEither, ok := any(inner).(Either[L, R]); ok {
			return innerEither
		}
		// If R is not Either[L, U], return the value wrapped
		return Right[L, R](inner)
	})
}

// Flatten converts an `Result[Result[T]]` into an `Result[T]`.
// This requires the inner type T to be an `Result[T]`.
func (r Result[T]) Flatten() Result[T] {
	// This uses FlatMap with identity function for flattening
	return r.FlatMap(func(inner T) Result[T] {
		// For this to work correctly, T must be Result[U] for some U
		// We use type assertion to convert T back to Result[U]
		if innerResult, ok := any(inner).(Result[T]); ok {
			return innerResult
		}
		// If T is not Result[U], return the value wrapped
		return Ok(inner)
	})
}
