//go:build ignore

package main

import (
	"errors"
	"fmt"
	"strconv"
)

// TODO 1
var (
	ErrNotFound     = errors.New("not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrInvalidInput = errors.New("invalid input")
)

// TODO 2
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error: field %q — %s", e.Field, e.Message)
}

// TODO 3
func parseAge(s string) (int, error) {
	if s == "" {
		return 0, fmt.Errorf("parseAge: %w", ErrInvalidInput)
	}

	age, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parseAge(%q): %w", s, err)
	}

	if age < 0 {
		return 0, fmt.Errorf("parseAge: %w", &ValidationError{
			Field:   "age",
			Message: "must be non-negative",
		})
	}

	return age, nil
}

// TODO 4
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("divide(%.0f, %.0f): %w", a, b, ErrInvalidInput)
	}
	return a / b, nil
}

// TODO 9
func safeDivide(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered from panic: %v", r)
		}
	}()
	return a / b, nil
}

func main() {
	// TODO 5
	n, err := strconv.Atoi("not-a-number")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Parsed:", n)
	}

	// TODO 6
	_, err = divide(10, 0)
	if errors.Is(err, ErrInvalidInput) {
		fmt.Println("Got invalid input error:", err)
	}

	// TODO 7
	_, err = parseAge("-5")
	var ve *ValidationError
	if errors.As(err, &ve) {
		fmt.Printf("Validation failed on field %q: %s\n", ve.Field, ve.Message)
	}

	// TODO 8
	inputs := []string{"25", "", "abc", "-5"}
	for _, input := range inputs {
		age, err := parseAge(input)
		if err != nil {
			fmt.Printf("Input %q: error = %v\n", input, err)
		} else {
			fmt.Printf("Input %q: age = %d\n", input, age)
		}
	}

	// TODO 9
	result, err := safeDivide(10, 0)
	if err != nil {
		fmt.Println("Safe divide error:", err)
	} else {
		fmt.Println("Result:", result)
	}

	result, err = safeDivide(10, 3)
	fmt.Println("10 / 3 =", result, "err:", err)
}
