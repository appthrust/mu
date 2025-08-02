package mu_test

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/appthrust/mu"
)

func ExampleResult_Recover() {
	// Recover from Err value
	err := mu.Err[int](errors.New("connection failed"))
	recovered := err.Recover(func(e error) int {
		// Provide a default value when there's an error
		if e.Error() == "connection failed" {
			return 42 // Default value for connection errors
		}
		return 0
	})
	fmt.Println("Err.Recover():", recovered.OrZero())

	// Recover with Ok value (no change)
	ok := mu.Ok(100)
	recovered2 := ok.Recover(func(_ error) int {
		return 42
	})
	fmt.Println("Ok(100).Recover():", recovered2.OrZero())

	// Output:
	// Err.Recover(): 42
	// Ok(100).Recover(): 100
}

func ExampleResult_RecoverF() {
	// RecoverF from Err value with fallback operation that might also fail
	err := mu.Err[int](errors.New("primary operation failed"))
	recovered := err.RecoverF(func(_ error) mu.Result[int] {
		// Try alternative operation
		return mu.Try(func() (int, error) {
			return strconv.Atoi("42") // Fallback: parse from string
		})
	})
	fmt.Println("Err.RecoverF() success:", recovered.IsOk())
	fmt.Println("Value:", recovered.OrZero())

	// RecoverF with fallback that also fails
	err2 := mu.Err[int](errors.New("primary operation failed"))
	recovered2 := err2.RecoverF(func(_ error) mu.Result[int] {
		// Alternative operation that also fails
		return mu.Try(func() (int, error) {
			return strconv.Atoi("not-a-number")
		})
	})
	fmt.Println("Err.RecoverF() failed:", recovered2.IsErr())

	// RecoverF with Ok value (no change)
	ok := mu.Ok(100)
	recovered3 := ok.RecoverF(func(_ error) mu.Result[int] {
		return mu.Ok(42)
	})
	fmt.Println("Ok(100).RecoverF():", recovered3.OrZero())

	// Output:
	// Err.RecoverF() success: true
	// Value: 42
	// Err.RecoverF() failed: true
	// Ok(100).RecoverF(): 100
}
