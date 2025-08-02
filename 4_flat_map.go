package mu

// FlatMap returns [None] if the option is [None], otherwise calls the function
// with the wrapped value and returns the result. Used for chaining operations.
// For type-changing operations (T→U), use [pkg/github.com/appthrust/mu/muo.FlatMapTo] instead. See package docs for details.
func (o Option[T]) FlatMap(f func(T) Option[T]) Option[T] {
	if val, ok := o.Unwrap(); ok {
		return f(val)
	}
	return None[T]()
}

// FlatMapLeft returns the original [Right] if the Either is a [Right],
// otherwise calls the function with the [Left] value and returns the new Either.
// For type-changing operations (L→L2), use [pkg/github.com/appthrust/mu/mue.FlatMapLeftTo] instead. See package docs for details.
func (e Either[L, R]) FlatMapLeft(f func(L) Either[L, R]) Either[L, R] {
	if leftVal, ok := e.UnwrapLeft(); ok {
		return f(leftVal)
	}
	return e
}

// FlatMap returns the original [Left] if the Either is a [Left],
// otherwise calls the function with the [Right] value and returns the new Either.
// For type-changing operations (R→R2), use [pkg/github.com/appthrust/mu/mue.FlatMapTo] instead. See package docs for details.
func (e Either[L, R]) FlatMap(f func(R) Either[L, R]) Either[L, R] {
	if rightVal, ok := e.Unwrap(); ok {
		return f(rightVal)
	}
	return e
}

// FlatMap returns the original [Err] if the result is an [Err],
// otherwise calls the function with the [Ok] value and returns the new Result[T].
// For type-changing operations (T→U), use [pkg/github.com/appthrust/mu/mur.FlatMapTo] instead. See package docs for details.
func (r Result[T]) FlatMap(f func(T) Result[T]) Result[T] {
	if val, ok := r.Unwrap(); ok {
		return f(val)
	}
	return r
}

// FlatMapErr applies a function to a contained [Err] value,
// returning a new Result. Used for error recovery operations.
// For type-changing operations (T→U), use [pkg/github.com/appthrust/mu/mur.FlatMapErrTo] instead. See package docs for details.
func (r Result[T]) FlatMapErr(f func(error) Result[T]) Result[T] {
	if err, ok := r.UnwrapErr(); ok {
		return f(err)
	}
	return r
}
