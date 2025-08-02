package mu

// IsSome returns true if the option is a [Some] value.
func (o Option[T]) IsSome() bool {
	return o.some
}

// IsNone returns true if the option is a [None] value.
func (o Option[T]) IsNone() bool {
	return !o.some
}

// IsLeft returns true if the Either is a [Left] value.
func (e Either[L, R]) IsLeft() bool {
	return e.isLeft
}

// IsRight returns true if the Either is a [Right] value.
func (e Either[L, R]) IsRight() bool {
	return !e.isLeft
}

// IsOk returns true if the result is [Ok].
func (r Result[T]) IsOk() bool {
	return r.err == nil
}

// IsErr returns true if the result is [Err].
func (r Result[T]) IsErr() bool {
	return r.err != nil
}
