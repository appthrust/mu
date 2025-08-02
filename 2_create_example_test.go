package mu_test

import (
	"errors"
	"fmt"

	"github.com/appthrust/mu"
)

func ExampleSome() {
	value := mu.Some(42)
	fmt.Println("Some(42):", value.IsSome())
	fmt.Println("Value:", value.OrZero())

	// Output:
	// Some(42): true
	// Value: 42
}

func ExampleNone() {
	value := mu.None[int]()
	fmt.Println("None[int]():", value.IsNone())
	fmt.Println("Value:", value.OrZero())

	// Output:
	// None[int](): true
	// Value: 0
}

func ExampleLeft() {
	either := mu.Left[string, int]("error message")
	fmt.Println("Left(\"error message\"):", either.IsLeft())
	fmt.Println("Left value:", either.LeftOrZero())

	// Output:
	// Left("error message"): true
	// Left value: error message
}

func ExampleRight() {
	either := mu.Right[string, int](42)
	fmt.Println("Right(42):", either.IsRight())
	fmt.Println("Right value:", either.OrZero())

	// Output:
	// Right(42): true
	// Right value: 42
}

func ExampleOk() {
	result := mu.Ok(42)
	fmt.Println("Ok(42):", result.IsOk())
	fmt.Println("Value:", result.OrZero())

	// Output:
	// Ok(42): true
	// Value: 42
}

func ExampleErr() {
	result := mu.Err[int](errors.New("something went wrong"))
	fmt.Println("Err(error):", result.IsErr())
	fmt.Println("Error:", result.ErrOrZero().Error())

	// Output:
	// Err(error): true
	// Error: something went wrong
}
