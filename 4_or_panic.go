package mu

// OrPanic returns the contained [Some] value.
// It panics if the option is [None]. OrPanic should only be used when the
// presence of a value is guaranteed by the program's logic.
func (o Option[T]) OrPanic() T {
	if val, ok := o.Unwrap(); ok {
		return val
	}
	panic("called OrPanic() on None")
}

// LeftOrPanic returns the contained [Left] value.
// It panics if the Either is a [Right].
func (e Either[L, R]) LeftOrPanic() L {
	if val, ok := e.UnwrapLeft(); ok {
		return val
	}
	panic("called LeftOrPanic() on Right")
}

// OrPanic returns the contained [Right] value.
// It panics if the Either is a [Left].
func (e Either[L, R]) OrPanic() R {
	if val, ok := e.Unwrap(); ok {
		return val
	}
	panic("called OrPanic() on Left")
}

// OrPanic returns the contained [Ok] value.
// It panics if the result is an [Err]. This should be used only when an Ok
// value is guaranteed.
func (r Result[T]) OrPanic() T {
	if val, ok := r.Unwrap(); ok {
		return val
	}
	panic("called OrPanic() on Err")
}

// ErrOrPanic returns the contained [Err] value.
// It panics if the result is [Ok].
func (r Result[T]) ErrOrPanic() error {
	if err, ok := r.UnwrapErr(); ok {
		return err
	}
	panic("called ErrOrPanic() on Ok")
}
