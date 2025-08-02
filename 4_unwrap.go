package mu

// Unwrap returns the contained value and a boolean indicating its presence.
func (o Option[T]) Unwrap() (T, bool) {
	if o.some {
		return o.value, true
	}
	var v T
	return v, false
}

// UnwrapLeft returns the [Left] value and a boolean indicating its presence.
func (e Either[L, R]) UnwrapLeft() (L, bool) {
	return e.Left().Unwrap()
}

// Unwrap returns the [Right] value and a boolean indicating its presence.
func (e Either[L, R]) Unwrap() (R, bool) {
	return e.Right().Unwrap()
}

// Unwrap returns the value and a boolean indicating its presence.
func (r Result[T]) Unwrap() (T, bool) {
	return r.Value().Unwrap()
}

// UnwrapErr returns the error and a boolean indicating its presence.
func (r Result[T]) UnwrapErr() (error, bool) { //nolint:revive
	return r.Error().Unwrap()
}
