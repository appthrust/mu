package mu

// Filter returns the option if it is a [Some] and its value matches the
// predicate, otherwise returns [None].
func (o Option[T]) Filter(f func(T) bool) Option[T] {
	if val, ok := o.Unwrap(); ok && f(val) {
		return o
	}
	return None[T]()
}
