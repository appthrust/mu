package mu

// Recover maps an [Err] to an [Ok] value by applying a recovery function to the
// error. An [Ok] value is returned unchanged.
func (r Result[T]) Recover(f func(error) T) Result[T] {
	if err, ok := r.UnwrapErr(); ok {
		return Ok(f(err))
	}
	return r
}

// RecoverF maps an [Err] to a new `Result[T]` by applying a recovery function.
// This allows for fallback operations that may themselves fail.
func (r Result[T]) RecoverF(f func(error) Result[T]) Result[T] {
	if err, ok := r.UnwrapErr(); ok {
		return f(err)
	}
	return r
}
