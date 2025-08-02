package mu

// Fold applies the function f to the contained value of `Option[T]` if it exists,
// returning the result. If the option is [None], it returns the result of the onNone function.
// For type-changing transformations (T→U), use [pkg/github.com/appthrust/mu/muo.Fold] instead. See package docs for details.
func (o Option[T]) Fold(onSome func(T) T, onNone func() T) T {
	if val, ok := o.Unwrap(); ok {
		return onSome(val)
	}
	return onNone()
}

// Fold applies the function f to the contained value of `Either[L, R]`,
// returning the result of onLeft or onRight depending on the variant.
// For type-changing transformations (L→U, R→U), use [pkg/github.com/appthrust/mu/mue.Fold] instead. See package docs for details.
func (e Either[L, R]) Fold(onLeft func(L) R, onRight func(R) R) R {
	if leftVal, ok := e.UnwrapLeft(); ok {
		return onLeft(leftVal)
	}
	rightVal, _ := e.Unwrap()
	return onRight(rightVal)
}

// Fold applies the function f to the contained value of Result[T] if it is Ok,
// returning the result. If the result is Err, it returns the result of the onErr function.
// For type-changing transformations (T→U), use mur.Fold instead. See package docs for details.
func (r Result[T]) Fold(onOk func(T) T, onErr func(error) T) T {
	if val, ok := r.Unwrap(); ok {
		return onOk(val)
	}
	err, _ := r.UnwrapErr()
	return onErr(err)
}
