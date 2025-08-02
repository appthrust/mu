package mu_test

import (
	"errors"
	"fmt"

	"github.com/appthrust/mu"
)

func ExampleOption_IsSome() {
	// Create a Some value
	someValue := mu.Some(42)
	fmt.Println("Some(42).IsSome():", someValue.IsSome())

	// Create a None value
	noneValue := mu.None[int]()
	fmt.Println("None[int]().IsSome():", noneValue.IsSome())

	// Output:
	// Some(42).IsSome(): true
	// None[int]().IsSome(): false
}

func ExampleOption_IsNone() {
	// Create a Some value
	someValue := mu.Some(42)
	fmt.Println("Some(42).IsNone():", someValue.IsNone())

	// Create a None value
	noneValue := mu.None[int]()
	fmt.Println("None[int]().IsNone():", noneValue.IsNone())

	// Output:
	// Some(42).IsNone(): false
	// None[int]().IsNone(): true
}

func ExampleEither_IsLeft() {
	// Create a Left value
	leftValue := mu.Left[string, int]("error")
	fmt.Println("Left(\"error\").IsLeft():", leftValue.IsLeft())

	// Create a Right value
	rightValue := mu.Right[string, int](42)
	fmt.Println("Right(42).IsLeft():", rightValue.IsLeft())

	// Output:
	// Left("error").IsLeft(): true
	// Right(42).IsLeft(): false
}

func ExampleEither_IsRight() {
	// Create a Left value
	leftValue := mu.Left[string, int]("error")
	fmt.Println("Left(\"error\").IsRight():", leftValue.IsRight())

	// Create a Right value
	rightValue := mu.Right[string, int](42)
	fmt.Println("Right(42).IsRight():", rightValue.IsRight())

	// Output:
	// Left("error").IsRight(): false
	// Right(42).IsRight(): true
}

func ExampleResult_IsOk() {
	// Create an Ok value
	okValue := mu.Ok(42)
	fmt.Println("Ok(42).IsOk():", okValue.IsOk())

	// Create an Err value
	errValue := mu.Err[int](errors.New("something went wrong"))
	fmt.Println("Err(error).IsOk():", errValue.IsOk())

	// Output:
	// Ok(42).IsOk(): true
	// Err(error).IsOk(): false
}

func ExampleResult_IsErr() {
	// Create an Ok value
	okValue := mu.Ok(42)
	fmt.Println("Ok(42).IsErr():", okValue.IsErr())

	// Create an Err value
	errValue := mu.Err[int](errors.New("something went wrong"))
	fmt.Println("Err(error).IsErr():", errValue.IsErr())

	// Output:
	// Ok(42).IsErr(): false
	// Err(error).IsErr(): true
}
