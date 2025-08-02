package mu

// Left returns the [Left] value as an `Option[L]`.
func (e Either[L, R]) Left() Option[L] {
	if e.isLeft {
		return Some(e.left)
	}
	return None[L]()
}

// Right returns the [Right] value as an `Option[R]`.
func (e Either[L, R]) Right() Option[R] {
	if !e.isLeft {
		return Some(e.right)
	}
	return None[R]()
}

// Value returns the value as an `Option[T]`.
func (r Result[T]) Value() Option[T] {
	if r.err == nil {
		return Some(r.value)
	}
	return None[T]()
}

// Error returns the error as an `Option[error]`.
func (r Result[T]) Error() Option[error] {
	if r.err != nil {
		return Some(r.err)
	}
	return None[error]()
}
