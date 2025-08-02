package mu

// Swap transforms an `Either[L, R]` into an `Either[R, L]`.
func (e Either[L, R]) Swap() Either[R, L] {
	if leftVal, ok := e.UnwrapLeft(); ok {
		return Right[R, L](leftVal)
	}
	rightVal, _ := e.Unwrap()
	return Left[R, L](rightVal)
}
