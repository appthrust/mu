package mu_test

import (
	"errors"
	"fmt"

	"github.com/appthrust/mu"
)

func ExampleOption_OrElse() {
	// OrElse with Some value
	some42 := mu.Some(42)
	result := some42.OrElse(100)
	fmt.Println("Some(42).OrElse(100):", result)

	// OrElse with None value
	none := mu.None[int]()
	result2 := none.OrElse(100)
	fmt.Println("None.OrElse(100):", result2)

	// Output:
	// Some(42).OrElse(100): 42
	// None.OrElse(100): 100
}

func ExampleOption_OrElseF() {
	// OrElseF with Some value
	some42 := mu.Some(42)
	result := some42.OrElseF(func() int { return 100 })
	fmt.Println("Some(42).OrElseF(func):", result)

	// OrElseF with None value
	none := mu.None[int]()
	result2 := none.OrElseF(func() int { return 100 })
	fmt.Println("None.OrElseF(func):", result2)

	// Output:
	// Some(42).OrElseF(func): 42
	// None.OrElseF(func): 100
}

func ExampleEither_LeftOrElse() {
	// LeftOrElse with Left value
	left := mu.Left[string, int]("error")
	result := left.LeftOrElse("fallback")
	fmt.Println("Left(\"error\").LeftOrElse(\"fallback\"):", result)

	// LeftOrElse with Right value
	right := mu.Right[string, int](42)
	result2 := right.LeftOrElse("fallback")
	fmt.Println("Right(42).LeftOrElse(\"fallback\"):", result2)

	// Output:
	// Left("error").LeftOrElse("fallback"): error
	// Right(42).LeftOrElse("fallback"): fallback
}

func ExampleEither_LeftOrElseF() {
	// LeftOrElseF with Left value
	left := mu.Left[string, int]("error")
	result := left.LeftOrElseF(func() string { return "fallback" })
	fmt.Println("Left(\"error\").LeftOrElseF(func):", result)

	// LeftOrElseF with Right value
	right := mu.Right[string, int](42)
	result2 := right.LeftOrElseF(func() string { return "fallback" })
	fmt.Println("Right(42).LeftOrElseF(func):", result2)

	// Output:
	// Left("error").LeftOrElseF(func): error
	// Right(42).LeftOrElseF(func): fallback
}

func ExampleEither_OrElse() {
	// OrElse with Right value
	right := mu.Right[string, int](42)
	result := right.OrElse(100)
	fmt.Println("Right(42).OrElse(100):", result)

	// OrElse with Left value
	left := mu.Left[string, int]("error")
	result2 := left.OrElse(100)
	fmt.Println("Left(\"error\").OrElse(100):", result2)

	// Output:
	// Right(42).OrElse(100): 42
	// Left("error").OrElse(100): 100
}

func ExampleEither_OrElseF() {
	// OrElseF with Right value
	right := mu.Right[string, int](42)
	result := right.OrElseF(func() int { return 100 })
	fmt.Println("Right(42).OrElseF(func):", result)

	// OrElseF with Left value
	left := mu.Left[string, int]("error")
	result2 := left.OrElseF(func() int { return 100 })
	fmt.Println("Left(\"error\").OrElseF(func):", result2)

	// Output:
	// Right(42).OrElseF(func): 42
	// Left("error").OrElseF(func): 100
}

func ExampleResult_OrElse() {
	// OrElse with Ok value
	ok := mu.Ok(42)
	result := ok.OrElse(100)
	fmt.Println("Ok(42).OrElse(100):", result)

	// OrElse with Err value
	err := mu.Err[int](errors.New("error"))
	result2 := err.OrElse(100)
	fmt.Println("Err.OrElse(100):", result2)

	// Output:
	// Ok(42).OrElse(100): 42
	// Err.OrElse(100): 100
}

func ExampleResult_OrElseF() {
	// OrElseF with Ok value
	ok := mu.Ok(42)
	result := ok.OrElseF(func() int { return 100 })
	fmt.Println("Ok(42).OrElseF(func):", result)

	// OrElseF with Err value
	err := mu.Err[int](errors.New("error"))
	result2 := err.OrElseF(func() int { return 100 })
	fmt.Println("Err.OrElseF(func):", result2)

	// Output:
	// Ok(42).OrElseF(func): 42
	// Err.OrElseF(func): 100
}

func ExampleResult_ErrOrElse() {
	// ErrOrElse with Err value
	err := mu.Err[int](errors.New("original error"))
	result := err.ErrOrElse(errors.New("fallback error"))
	fmt.Println("Err.ErrOrElse(fallback):", result.Error())

	// ErrOrElse with Ok value
	ok := mu.Ok(42)
	result2 := ok.ErrOrElse(errors.New("fallback error"))
	fmt.Println("Ok(42).ErrOrElse(fallback):", result2.Error())

	// Output:
	// Err.ErrOrElse(fallback): original error
	// Ok(42).ErrOrElse(fallback): fallback error
}

func ExampleResult_ErrOrElseF() {
	// ErrOrElseF with Err value
	err := mu.Err[int](errors.New("original error"))
	result := err.ErrOrElseF(func() error { return errors.New("fallback error") })
	fmt.Println("Err.ErrOrElseF(func):", result.Error())

	// ErrOrElseF with Ok value
	ok := mu.Ok(42)
	result2 := ok.ErrOrElseF(func() error { return errors.New("fallback error") })
	fmt.Println("Ok(42).ErrOrElseF(func):", result2.Error())

	// Output:
	// Err.ErrOrElseF(func): original error
	// Ok(42).ErrOrElseF(func): fallback error
}
