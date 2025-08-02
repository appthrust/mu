package mu_test

import (
	"fmt"

	"github.com/appthrust/mu"
)

func ExampleEither_Swap() {
	// Swap Left to Right
	left := mu.Left[string, int]("error message")
	swapped := left.Swap()
	fmt.Println("Left(\"error message\").Swap() is Right:", swapped.IsRight())
	fmt.Println("Right value:", swapped.OrZero())

	// Swap Right to Left
	right := mu.Right[string, int](42)
	swapped2 := right.Swap()
	fmt.Println("Right(42).Swap() is Left:", swapped2.IsLeft())
	fmt.Println("Left value:", swapped2.LeftOrZero())

	// Demonstrate type transformation: Either[string, int] -> Either[int, string]
	original := mu.Left[string, int]("hello")
	swapped3 := original.Swap() // Now Either[int, string]
	fmt.Println("Original Left(\"hello\") becomes Right:", swapped3.IsRight())
	fmt.Println("New Right value:", swapped3.OrZero())

	// Output:
	// Left("error message").Swap() is Right: true
	// Right value: error message
	// Right(42).Swap() is Left: true
	// Left value: 42
	// Original Left("hello") becomes Right: true
	// New Right value: hello
}
