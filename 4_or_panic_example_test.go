package mu_test

import (
	"errors"
	"fmt"

	"github.com/appthrust/mu"
)

func ExampleOption_OrPanic() {
	// OrPanic with Some value (safe)
	some42 := mu.Some(42)
	result := some42.OrPanic()
	fmt.Println("Some(42).OrPanic():", result)

	// OrPanic with None would panic, so we show safe usage
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("None.OrPanic() panicked:", r)
		}
	}()
	none := mu.None[int]()
	_ = none.OrPanic() // This will panic

	// Output:
	// Some(42).OrPanic(): 42
	// None.OrPanic() panicked: called OrPanic() on None
}

func ExampleEither_LeftOrPanic() {
	// LeftOrPanic with Left value (safe)
	left := mu.Left[string, int]("error")
	result := left.LeftOrPanic()
	fmt.Println("Left(\"error\").LeftOrPanic():", result)

	// LeftOrPanic with Right would panic, so we show safe usage
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Right.LeftOrPanic() panicked:", r)
		}
	}()
	right := mu.Right[string, int](42)
	_ = right.LeftOrPanic() // This will panic

	// Output:
	// Left("error").LeftOrPanic(): error
	// Right.LeftOrPanic() panicked: called LeftOrPanic() on Right
}

func ExampleEither_OrPanic() {
	// OrPanic with Right value (safe)
	right := mu.Right[string, int](42)
	result := right.OrPanic()
	fmt.Println("Right(42).OrPanic():", result)

	// OrPanic with Left would panic, so we show safe usage
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Left.OrPanic() panicked:", r)
		}
	}()
	left := mu.Left[string, int]("error")
	_ = left.OrPanic() // This will panic

	// Output:
	// Right(42).OrPanic(): 42
	// Left.OrPanic() panicked: called OrPanic() on Left
}

func ExampleResult_OrPanic() {
	// OrPanic with Ok value (safe)
	ok := mu.Ok(42)
	result := ok.OrPanic()
	fmt.Println("Ok(42).OrPanic():", result)

	// OrPanic with Err would panic, so we show safe usage
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Err.OrPanic() panicked:", r)
		}
	}()
	err := mu.Err[int](errors.New("error"))
	_ = err.OrPanic() // This will panic

	// Output:
	// Ok(42).OrPanic(): 42
	// Err.OrPanic() panicked: called OrPanic() on Err
}

func ExampleResult_ErrOrPanic() {
	// ErrOrPanic with Err value (safe)
	err := mu.Err[int](errors.New("something went wrong"))
	result := err.ErrOrPanic()
	fmt.Println("Err.ErrOrPanic():", result.Error())

	// ErrOrPanic with Ok would panic, so we show safe usage
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Ok.ErrOrPanic() panicked:", r)
		}
	}()
	ok := mu.Ok(42)
	_ = ok.ErrOrPanic() // This will panic

	// Output:
	// Err.ErrOrPanic(): something went wrong
	// Ok.ErrOrPanic() panicked: called ErrOrPanic() on Ok
}
