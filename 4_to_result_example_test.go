package mu_test

import (
	"errors"
	"fmt"

	"github.com/appthrust/mu"
)

func ExampleOption_ToResult() {
	// ToResult with Some value
	some42 := mu.Some(42)
	result := some42.ToResult(errors.New("not found"))
	fmt.Println("Some(42).ToResult():", result.IsOk())
	fmt.Println("Value:", result.OrZero())

	// ToResult with None value
	none := mu.None[int]()
	result2 := none.ToResult(errors.New("value not found"))
	fmt.Println("None.ToResult():", result2.IsErr())
	fmt.Println("Error:", result2.ErrOrZero().Error())

	// Example use case: converting optional database result to Result
	userOpt := mu.Some("john_doe")
	userResult := userOpt.ToResult(errors.New("user not found"))
	fmt.Println("User found:", userResult.IsOk())
	fmt.Println("Username:", userResult.OrElse("unknown"))

	// Another example with None
	emptyOpt := mu.None[string]()
	emptyResult := emptyOpt.ToResult(errors.New("no data available"))
	fmt.Println("Empty data:", emptyResult.IsErr())
	fmt.Println("Fallback:", emptyResult.OrElse("default"))

	// Output:
	// Some(42).ToResult(): true
	// Value: 42
	// None.ToResult(): true
	// Error: value not found
	// User found: true
	// Username: john_doe
	// Empty data: true
	// Fallback: default
}
