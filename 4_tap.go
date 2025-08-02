package mu

// Tap calls the given function with the contained value if the option is [Some].
// It is used for side-effects and returns the original `Option[T]`.
func (o Option[T]) Tap(f func(T)) Option[T] {
	if val, ok := o.Unwrap(); ok {
		f(val)
	}
	return o
}

// TapLeft calls the given function with the contained [Left] value if the Either is a [Left].
// It is used for side-effects and returns the original Either.
func (e Either[L, R]) TapLeft(f func(L)) Either[L, R] {
	if leftVal, ok := e.UnwrapLeft(); ok {
		f(leftVal)
	}
	return e
}

// Tap calls the given function with the contained Right value if the Either is a Right.
// It is used for side-effects and returns the original Either.
func (e Either[L, R]) Tap(f func(R)) Either[L, R] {
	if rightVal, ok := e.Unwrap(); ok {
		f(rightVal)
	}
	return e
}

// Tap calls the given function with the contained value if the result is Ok.
// It is used for side-effects and returns the original Result.
func (r Result[T]) Tap(f func(T)) Result[T] {
	if val, ok := r.Unwrap(); ok {
		f(val)
	}
	return r
}

// TapErr calls the given function with the contained error if the result is Err.
// It is used for side-effects (like logging) and returns the original Result.
func (r Result[T]) TapErr(f func(error)) Result[T] {
	if err, ok := r.UnwrapErr(); ok {
		f(err)
	}
	return r
}
