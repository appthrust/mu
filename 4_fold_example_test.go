package mu_test

import (
	"errors"
	"fmt"

	"github.com/appthrust/mu"
)

func ExampleOption_Fold() {
	// Fold with Some value
	some42 := mu.Some(42)
	result := some42.Fold(
		func(x int) int { return x * 2 }, // onSome
		func() int { return -1 },         // onNone
	)
	fmt.Println("Some(42).Fold(x*2, -1):", result)

	// Fold with None value
	none := mu.None[int]()
	result2 := none.Fold(
		func(x int) int { return x * 2 }, // onSome
		func() int { return -1 },         // onNone
	)
	fmt.Println("None.Fold(x*2, -1):", result2)

	// Output:
	// Some(42).Fold(x*2, -1): 84
	// None.Fold(x*2, -1): -1
}

func ExampleEither_Fold() {
	// Fold with Left value
	left := mu.Left[string, int]("error")
	result := left.Fold(
		func(s string) int { return len(s) }, // onLeft
		func(x int) int { return x * 2 },     // onRight
	)
	fmt.Println("Left(\"error\").Fold(len, x*2):", result)

	// Fold with Right value
	right := mu.Right[string, int](42)
	result2 := right.Fold(
		func(s string) int { return len(s) }, // onLeft
		func(x int) int { return x * 2 },     // onRight
	)
	fmt.Println("Right(42).Fold(len, x*2):", result2)

	// Output:
	// Left("error").Fold(len, x*2): 5
	// Right(42).Fold(len, x*2): 84
}

func ExampleResult_Fold() {
	// Fold with Ok value
	ok := mu.Ok(42)
	result := ok.Fold(
		func(x int) int { return x * 2 },            // onOk
		func(e error) int { return len(e.Error()) }, // onErr
	)
	fmt.Println("Ok(42).Fold(x*2, len(err)):", result)

	// Fold with Err value
	err := mu.Err[int](errors.New("error"))
	result2 := err.Fold(
		func(x int) int { return x * 2 },            // onOk
		func(e error) int { return len(e.Error()) }, // onErr
	)
	fmt.Println("Err(\"error\").Fold(x*2, len(err)):", result2)

	// Output:
	// Ok(42).Fold(x*2, len(err)): 84
	// Err("error").Fold(x*2, len(err)): 5
}
