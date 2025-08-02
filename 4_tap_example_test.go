package mu_test

import (
	"errors"
	"fmt"

	"github.com/appthrust/mu"
)

func ExampleOption_Tap() {
	// Tap with Some value (executes side effect)
	some42 := mu.Some(42)
	result := some42.Tap(func(x int) {
		fmt.Println("Side effect: processing value", x)
	})
	fmt.Println("Some(42).Tap() returns same value:", result.OrZero())

	// Tap with None value (no side effect)
	none := mu.None[int]()
	result2 := none.Tap(func(_ int) {
		fmt.Println("This won't be called")
	})
	fmt.Println("None.Tap() returns None:", result2.IsNone())

	// Output:
	// Side effect: processing value 42
	// Some(42).Tap() returns same value: 42
	// None.Tap() returns None: true
}

func ExampleEither_TapLeft() {
	// TapLeft with Left value (executes side effect)
	left := mu.Left[string, int]("error occurred")
	result := left.TapLeft(func(s string) {
		fmt.Println("Logging error:", s)
	})
	fmt.Println("Left.TapLeft() returns same value:", result.LeftOrZero())

	// TapLeft with Right value (no side effect)
	right := mu.Right[string, int](42)
	result2 := right.TapLeft(func(_ string) {
		fmt.Println("This won't be called")
	})
	fmt.Println("Right.TapLeft() returns same value:", result2.OrZero())

	// Output:
	// Logging error: error occurred
	// Left.TapLeft() returns same value: error occurred
	// Right.TapLeft() returns same value: 42
}

func ExampleEither_Tap() {
	// Tap with Right value (executes side effect)
	right := mu.Right[string, int](42)
	result := right.Tap(func(x int) {
		fmt.Println("Processing right value:", x)
	})
	fmt.Println("Right.Tap() returns same value:", result.OrZero())

	// Tap with Left value (no side effect)
	left := mu.Left[string, int]("error")
	result2 := left.Tap(func(_ int) {
		fmt.Println("This won't be called")
	})
	fmt.Println("Left.Tap() returns same value:", result2.LeftOrZero())

	// Output:
	// Processing right value: 42
	// Right.Tap() returns same value: 42
	// Left.Tap() returns same value: error
}

func ExampleResult_Tap() {
	// Tap with Ok value (executes side effect)
	ok := mu.Ok(42)
	result := ok.Tap(func(x int) {
		fmt.Println("Processing successful result:", x)
	})
	fmt.Println("Ok.Tap() returns same value:", result.OrZero())

	// Tap with Err value (no side effect)
	err := mu.Err[int](errors.New("operation failed"))
	result2 := err.Tap(func(_ int) {
		fmt.Println("This won't be called")
	})
	fmt.Println("Err.Tap() returns same error:", result2.ErrOrZero().Error())

	// Output:
	// Processing successful result: 42
	// Ok.Tap() returns same value: 42
	// Err.Tap() returns same error: operation failed
}

func ExampleResult_TapErr() {
	// TapErr with Err value (executes side effect)
	err := mu.Err[int](errors.New("operation failed"))
	result := err.TapErr(func(e error) {
		fmt.Println("Logging error:", e.Error())
	})
	fmt.Println("Err.TapErr() returns same error:", result.ErrOrZero().Error())

	// TapErr with Ok value (no side effect)
	ok := mu.Ok(42)
	result2 := ok.TapErr(func(_ error) {
		fmt.Println("This won't be called")
	})
	fmt.Println("Ok.TapErr() returns same value:", result2.OrZero())

	// Output:
	// Logging error: operation failed
	// Err.TapErr() returns same error: operation failed
	// Ok.TapErr() returns same value: 42
}
