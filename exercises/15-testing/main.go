// Exercise 15: Testing
//
// Learn: unit tests, table-driven tests, test helpers, benchmarks, test coverage
//
// Go has testing built into the language — no external framework needed!
// Files ending in _test.go are test files. Functions starting with Test are tests.
// Run: go test ./...

package main

import "fmt"

// TODO 1: Implement these functions, then write tests in main_test.go

// Add returns the sum of two integers.
func Add(a, b int) int {
	// TODO: implement
	return 0
}

// IsEven returns true if n is even.
func IsEven(n int) bool {
	// TODO: implement
	return false
}

// Reverse returns the input string reversed.
func Reverse(s string) string {
	// TODO: implement
	return ""
}

// Fibonacci returns the nth Fibonacci number (0-indexed).
// Fib(0)=0, Fib(1)=1, Fib(2)=1, Fib(3)=2, Fib(4)=3, Fib(5)=5
func Fibonacci(n int) int {
	// TODO: implement
	return 0
}

func main() {
	fmt.Println("Implement the functions above, then run: go test -v")
	fmt.Println("For coverage: go test -cover")
	fmt.Println("For benchmarks: go test -bench=.")
}
