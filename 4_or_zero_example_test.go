package mu_test

import (
	"errors"
	"fmt"

	"github.com/appthrust/mu"
)

func ExampleOption_OrZero() {
	// OrZero with Some value
	some42 := mu.Some(42)
	result := some42.OrZero()
	fmt.Println("Some(42).OrZero():", result)

	// OrZero with None value
	none := mu.None[int]()
	result2 := none.OrZero()
	fmt.Println("None.OrZero():", result2)

	// OrZero with string type
	someStr := mu.Some("hello")
	noneStr := mu.None[string]()
	fmt.Println("Some(\"hello\").OrZero():", someStr.OrZero())
	fmt.Println("None[string].OrZero():", noneStr.OrZero())

	// Output:
	// Some(42).OrZero(): 42
	// None.OrZero(): 0
	// Some("hello").OrZero(): hello
	// None[string].OrZero():
}

func ExampleEither_LeftOrZero() {
	// LeftOrZero with Left value
	left := mu.Left[string, int]("error")
	result := left.LeftOrZero()
	fmt.Println("Left(\"error\").LeftOrZero():", result)

	// LeftOrZero with Right value
	right := mu.Right[string, int](42)
	result2 := right.LeftOrZero()
	fmt.Println("Right(42).LeftOrZero():", result2)

	// Output:
	// Left("error").LeftOrZero(): error
	// Right(42).LeftOrZero():
}

func ExampleEither_OrZero() {
	// OrZero with Right value
	right := mu.Right[string, int](42)
	result := right.OrZero()
	fmt.Println("Right(42).OrZero():", result)

	// OrZero with Left value
	left := mu.Left[string, int]("error")
	result2 := left.OrZero()
	fmt.Println("Left(\"error\").OrZero():", result2)

	// Output:
	// Right(42).OrZero(): 42
	// Left("error").OrZero(): 0
}

func ExampleResult_OrZero() {
	// OrZero with Ok value
	ok := mu.Ok(42)
	result := ok.OrZero()
	fmt.Println("Ok(42).OrZero():", result)

	// OrZero with Err value
	err := mu.Err[int](errors.New("error"))
	result2 := err.OrZero()
	fmt.Println("Err.OrZero():", result2)

	// OrZero with string type
	okStr := mu.Ok("hello")
	errStr := mu.Err[string](errors.New("error"))
	fmt.Println("Ok(\"hello\").OrZero():", okStr.OrZero())
	fmt.Println("Err[string].OrZero():", errStr.OrZero())

	// Output:
	// Ok(42).OrZero(): 42
	// Err.OrZero(): 0
	// Ok("hello").OrZero(): hello
	// Err[string].OrZero():
}

func ExampleResult_ErrOrZero() {
	// ErrOrZero with Err value
	err := mu.Err[int](errors.New("something went wrong"))
	result := err.ErrOrZero()
	fmt.Println("Err.ErrOrZero():", result.Error())

	// ErrOrZero with Ok value
	ok := mu.Ok(42)
	result2 := ok.ErrOrZero()
	fmt.Println("Ok(42).ErrOrZero():", result2 == nil)

	// Output:
	// Err.ErrOrZero(): something went wrong
	// Ok(42).ErrOrZero(): true
}
