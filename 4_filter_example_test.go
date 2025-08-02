package mu_test

import (
	"fmt"

	"github.com/appthrust/mu"
)

func ExampleOption_Filter() {
	// Filter with Some value that matches predicate
	some42 := mu.Some(42)
	filtered := some42.Filter(func(x int) bool { return x > 40 })
	fmt.Println("Some(42).Filter(>40):", filtered.IsSome())
	fmt.Println("Value:", filtered.OrZero())

	// Filter with Some value that doesn't match predicate
	filtered2 := some42.Filter(func(x int) bool { return x < 40 })
	fmt.Println("Some(42).Filter(<40):", filtered2.IsNone())

	// Filter with None value
	none := mu.None[int]()
	filtered3 := none.Filter(func(x int) bool { return x > 40 })
	fmt.Println("None.Filter(>40):", filtered3.IsNone())

	// Output:
	// Some(42).Filter(>40): true
	// Value: 42
	// Some(42).Filter(<40): true
	// None.Filter(>40): true
}
