package mu

// OrZero returns the contained [Some] value or the zero value of type T
// if the option is [None].
func (o Option[T]) OrZero() T {
	val, _ := o.Unwrap()
	return val
}

// LeftOrZero returns the contained [Left] value or the zero value of type L
// if the Either is a [Right].
func (e Either[L, R]) LeftOrZero() L {
	val, _ := e.UnwrapLeft()
	return val
}

// OrZero returns the contained [Right] value or the zero value of type R
// if the Either is a [Left].
func (e Either[L, R]) OrZero() R {
	val, _ := e.Unwrap()
	return val
}

// OrZero returns the contained [Ok] value or the zero value of type T
// if the result is an [Err].
func (r Result[T]) OrZero() T {
	val, _ := r.Unwrap()
	return val
}

// ErrOrZero returns the contained error if the result is an [Err], otherwise nil.
func (r Result[T]) ErrOrZero() error {
	err, _ := r.UnwrapErr()
	return err
}
