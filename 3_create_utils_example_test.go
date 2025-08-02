package mu_test

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/appthrust/mu"
)

func ExampleTry() {
	// Success case
	successResult := mu.Try(func() (int, error) {
		return strconv.Atoi("42")
	})
	fmt.Println("Try success:", successResult.IsOk())
	fmt.Println("Value:", successResult.OrZero())

	// Error case
	errorResult := mu.Try(func() (int, error) {
		return strconv.Atoi("not-a-number")
	})
	fmt.Println("Try error:", errorResult.IsErr())

	// Output:
	// Try success: true
	// Value: 42
	// Try error: true
}

func ExampleTry0() {
	// Success case
	successResult := mu.Try0(func() error {
		// Some operation that might fail
		return nil
	})
	fmt.Println("Try0 success:", successResult.IsOk())

	// Error case
	errorResult := mu.Try0(func() error {
		return errors.New("operation failed")
	})
	fmt.Println("Try0 error:", errorResult.IsErr())
	fmt.Println("Error message:", errorResult.ErrOrZero().Error())

	// Output:
	// Try0 success: true
	// Try0 error: true
	// Error message: operation failed
}
