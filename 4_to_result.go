package mu

// ToResult converts the `Option[T]` to a `Result[T]`.
// If the option is [Some], it returns `Ok(value)`. If it is [None], it returns
// `Err(err)` with the provided error.
func (o Option[T]) ToResult(err error) Result[T] {
	if val, ok := o.Unwrap(); ok {
		return Ok(val)
	}
	return Err[T](err)
}
