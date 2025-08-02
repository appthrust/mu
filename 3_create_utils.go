package mu

// Try executes a function that returns (T, error) and wraps the outcome in a `Result[T]`.
// If the function returns a nil error, it returns `Ok(value)`.
// If the function returns a non-nil error, it returns `Err(error)`.
func Try[T any](f func() (T, error)) Result[T] {
	value, err := f()
	if err != nil {
		return Err[T](err)
	}
	return Ok(value)
}

// Try0 executes a function that returns only an error and wraps the outcome in a `Result[Unit]`.
// If the function returns nil, it returns `Ok(UnitValue)`.
// If the function returns a non-nil error, it returns `Err(error)`.
// This is useful for operations that can fail but don't produce a meaningful value.
func Try0(f func() error) Result[Unit] {
	err := f()
	if err != nil {
		return Err[Unit](err)
	}
	return Ok(UnitValue)
}
