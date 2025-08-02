package mu

// Unpack converts Result[T] back to Go's standard (value, error) pattern.
// If the Result is Ok, returns (value, nil).
// If the Result is Err, returns (zero_value, error).
func (r Result[T]) Unpack() (T, error) {
	if value, ok := r.Unwrap(); ok {
		return value, nil
	}
	if err, ok := r.UnwrapErr(); ok {
		var zero T
		return zero, err
	}
	// This should never happen in a well-formed Result
	var zero T
	return zero, nil
}
