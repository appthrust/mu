package mu

// OrElse returns the contained [Some] value or the provided fallback value
// if the option is [None].
func (o Option[T]) OrElse(fallback T) T {
	if val, ok := o.Unwrap(); ok {
		return val
	}
	return fallback
}

// OrElseF returns the contained [Some] value or computes it from a closure
// if the option is [None]. The closure is lazily evaluated.
func (o Option[T]) OrElseF(fallback func() T) T {
	if val, ok := o.Unwrap(); ok {
		return val
	}
	return fallback()
}

// LeftOrElse returns the contained [Left] value or the provided fallback value
// if the Either is a [Right].
func (e Either[L, R]) LeftOrElse(fallback L) L {
	if val, ok := e.UnwrapLeft(); ok {
		return val
	}
	return fallback
}

// LeftOrElseF returns the contained [Left] value or computes it from a closure
// if the Either is a [Right]. The closure is lazily evaluated.
func (e Either[L, R]) LeftOrElseF(fallback func() L) L {
	if val, ok := e.UnwrapLeft(); ok {
		return val
	}
	return fallback()
}

// OrElse returns the contained [Right] value or the provided fallback value
// if the Either is a [Left].
func (e Either[L, R]) OrElse(fallback R) R {
	if val, ok := e.Unwrap(); ok {
		return val
	}
	return fallback
}

// OrElseF returns the contained [Right] value or computes it from a closure
// if the Either is a [Left]. The closure is lazily evaluated.
func (e Either[L, R]) OrElseF(fallback func() R) R {
	if val, ok := e.Unwrap(); ok {
		return val
	}
	return fallback()
}

// OrElse returns the contained [Ok] value or the provided fallback value
// if the result is an [Err].
func (r Result[T]) OrElse(fallback T) T {
	if val, ok := r.Unwrap(); ok {
		return val
	}
	return fallback
}

// OrElseF returns the contained [Ok] value or computes it from a closure
// if the result is an [Err]. The closure is lazily evaluated.
func (r Result[T]) OrElseF(fallback func() T) T {
	if val, ok := r.Unwrap(); ok {
		return val
	}
	return fallback()
}

// ErrOrElse returns the contained [Err] value or the provided fallback value
// if the result is an [Ok].
func (r Result[T]) ErrOrElse(fallback error) error {
	if err, ok := r.UnwrapErr(); ok {
		return err
	}
	return fallback
}

// ErrOrElseF returns the contained [Err] value or computes it from a closure
// if the result is an [Ok]. The closure is lazily evaluated.
func (r Result[T]) ErrOrElseF(fallback func() error) error {
	if err, ok := r.UnwrapErr(); ok {
		return err
	}
	return fallback()
}
