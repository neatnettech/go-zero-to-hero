// Exercise 10: Error Handling
//
// Learn: error interface, custom errors, wrapping, sentinel errors, panic/recover
//
// Go handles errors explicitly — no exceptions, no try/catch.
// Errors are VALUES returned from functions. This is a core Go philosophy:
// "Don't just check errors, handle them gracefully."

package main

import (
	"errors"
	"fmt"
	"strconv"
)

// === SENTINEL ERRORS ===

// TODO 1: Define sentinel errors (package-level error variables)
// Convention: Err prefix for sentinel errors.
// var (
//     ErrNotFound     = errors.New("not found")
//     ErrUnauthorized = errors.New("unauthorized")
//     ErrInvalidInput = errors.New("invalid input")
// )

// === CUSTOM ERROR TYPES ===

// TODO 2: Define a custom error type with extra context
// type ValidationError struct {
//     Field   string
//     Message string
// }
//
// func (e *ValidationError) Error() string {
//     return fmt.Sprintf("validation error: field %q — %s", e.Field, e.Message)
// }

// === FUNCTIONS THAT RETURN ERRORS ===

// TODO 3: Write a function `parseAge` that:
// - Takes a string and returns (int, error)
// - Returns ErrInvalidInput if string is empty
// - Returns a ValidationError if the parsed number is negative
// - Uses strconv.Atoi to parse (which can also return an error)
// - Wraps errors with fmt.Errorf("parseAge: %w", err) for context

// TODO 4: Write a function `divide` that returns a wrapped error
// func divide(a, b float64) (float64, error) {
//     if b == 0 {
//         return 0, fmt.Errorf("divide(%f, %f): %w", a, b, ErrInvalidInput)
//     }
//     return a / b, nil
// }

func main() {
	// === BASIC ERROR HANDLING ===

	// TODO 5: Parse a number and handle the error
	// n, err := strconv.Atoi("not-a-number")
	// if err != nil {
	//     fmt.Println("Error:", err)
	// } else {
	//     fmt.Println("Parsed:", n)
	// }

	// === CHECKING ERROR TYPES ===

	// TODO 6: Use errors.Is to check for sentinel errors
	// err := divide(10, 0)
	// if errors.Is(err, ErrInvalidInput) {
	//     fmt.Println("Got invalid input error!")
	// }

	// TODO 7: Use errors.As to extract a custom error type
	// _, err = parseAge("-5")
	// var ve *ValidationError
	// if errors.As(err, &ve) {
	//     fmt.Printf("Validation failed on field %q: %s\n", ve.Field, ve.Message)
	// }

	// === ERROR WRAPPING ===

	// TODO 8: Demonstrate error wrapping chain
	// Process: call parseAge with various inputs and print the full error chain
	// inputs := []string{"25", "", "abc", "-5"}
	// for _, input := range inputs {
	//     age, err := parseAge(input)
	//     if err != nil {
	//         fmt.Printf("Input %q: error = %v\n", input, err)
	//     } else {
	//         fmt.Printf("Input %q: age = %d\n", input, age)
	//     }
	// }

	// === PANIC AND RECOVER ===

	// TODO 9: Demonstrate panic and recover
	// panic is for truly UNRECOVERABLE situations (not normal errors!)
	// recover is used in deferred functions to catch panics
	//
	// func safeDivide(a, b int) (result int, err error) {
	//     defer func() {
	//         if r := recover(); r != nil {
	//             err = fmt.Errorf("recovered from panic: %v", r)
	//         }
	//     }()
	//     return a / b, nil  // panics if b == 0 (integer division by zero)
	// }

	_ = fmt.Println
	_ = strconv.Atoi
	_ = errors.New
}
