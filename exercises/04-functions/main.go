// Exercise 04: Functions
//
// Learn: parameters, return values, multiple returns, named returns,
//        variadic functions, first-class functions, closures
//
// Functions are central to Go. Go favors small, focused functions.
// Functions are first-class values — you can pass them around.

package main

import (
	"fmt"
	"strings"
)

// TODO 1: Write a function `greet` that takes a name (string) and returns a greeting string
// func greet(name string) string { ... }

// TODO 2: Write a function `divide` that returns TWO values: result and error
// This is THE Go pattern for error handling.
// func divide(a, b float64) (float64, error) { ... }
// If b is 0, return 0 and an error (fmt.Errorf("division by zero"))

// TODO 3: Write a function `sum` that accepts a variadic number of ints
// Variadic functions use ... syntax.
// func sum(nums ...int) int { ... }

// TODO 4: Write a function `apply` that takes a slice of ints and a function,
// and returns a new slice with the function applied to each element.
// func apply(nums []int, fn func(int) int) []int { ... }

func main() {
	// Test TODO 1
	// fmt.Println(greet("Gopher"))

	// Test TODO 2
	// result, err := divide(10, 3)
	// if err != nil {
	//     fmt.Println("Error:", err)
	// } else {
	//     fmt.Printf("10 / 3 = %.2f\n", result)
	// }
	// _, err2 := divide(10, 0)
	// fmt.Println("Error:", err2)

	// Test TODO 3
	// fmt.Println("Sum:", sum(1, 2, 3, 4, 5))
	// nums := []int{10, 20, 30}
	// fmt.Println("Sum:", sum(nums...))  // spread a slice with ...

	// Test TODO 4
	// numbers := []int{1, 2, 3, 4, 5}
	// doubled := apply(numbers, func(n int) int { return n * 2 })
	// fmt.Println("Doubled:", doubled)

	// === CLOSURES ===

	// TODO 5: Create a `counter` function that returns a closure.
	// Each call to the returned function should increment and return a count.
	// func counter() func() int { ... }
	//
	// c := counter()
	// fmt.Println(c()) // 1
	// fmt.Println(c()) // 2
	// fmt.Println(c()) // 3

	// === CHALLENGE ===

	// TODO 6: Write a `compose` function that takes two functions and returns
	// their composition: compose(f, g)(x) = f(g(x))
	// func compose(f, g func(int) int) func(int) int { ... }
	//
	// double := func(x int) int { return x * 2 }
	// addOne := func(x int) int { return x + 1 }
	// doubleThenAdd := compose(addOne, double)
	// fmt.Println(doubleThenAdd(5)) // 11 (5*2 + 1)

	_ = fmt.Println
	_ = strings.ToUpper
}
