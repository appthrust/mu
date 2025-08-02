package mu

// Some returns an `Option[T]` that contains the given value.
func Some[T any](value T) Option[T] {
	return Option[T]{value: value, some: true}
}

// None returns an `Option[T]` that represents an absent value.
func None[T any]() Option[T] {
	return Option[T]{some: false}
}

// Left returns an `Either[L, R]` that contains a [Left] value.
func Left[L any, R any](value L) Either[L, R] {
	return Either[L, R]{left: value, isLeft: true}
}

// Right returns an `Either[L, R]` that contains a [Right] value.
func Right[L any, R any](value R) Either[L, R] {
	return Either[L, R]{right: value, isLeft: false}
}

// Ok returns a `Result[T]` that represents a successful operation with a value.
func Ok[T any](value T) Result[T] {
	return Result[T]{value: value}
}

// Err returns a `Result[T]` that represents a failed operation with an error.
func Err[T any](err error) Result[T] {
	if err == nil {
		panic("err must not be nil")
	}
	return Result[T]{err: err}
}
