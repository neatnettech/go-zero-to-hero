// Exercise 02: Variables and Types
//
// Learn: var, :=, basic types, zero values, constants, type conversion
//
// Go is statically typed — every variable has a fixed type at compile time.
// Go has zero values: uninitialized variables get a default (0, "", false, nil).

package main

import "fmt"

func main() {
	// === DECLARING VARIABLES ===

	// TODO 1: Declare an integer variable `age` using `var` with explicit type
	// Hint: var age int = 25

	// TODO 2: Declare a string variable `name` using short declaration `:=`
	// The `:=` operator infers the type automatically.
	// Hint: name := "Gopher"

	// TODO 3: Declare multiple variables in a block
	// var (
	//     height float64 = 1.75
	//     isStudent bool = true
	// )

	// === ZERO VALUES ===

	// TODO 4: Declare these variables WITHOUT assigning values, then print them.
	// What are their zero values?
	// var i int
	// var f float64
	// var b bool
	// var s string
	// fmt.Printf("int: %d, float64: %f, bool: %t, string: %q\n", i, f, b, s)

	// === CONSTANTS ===

	// TODO 5: Declare a constant `Pi` with value 3.14159
	// Constants use `const` and cannot be changed after declaration.
	// Hint: const Pi = 3.14159

	// === TYPE CONVERSION ===

	// TODO 6: Convert between types
	// Go requires EXPLICIT type conversion (no implicit casting).
	// Convert an int to float64 and a float64 to int. Print both.
	// Hint:
	// x := 42
	// y := float64(x)
	// z := int(3.99)  // What value does z have? (truncates, doesn't round!)

	// === CHALLENGE ===

	// TODO 7: Declare a byte variable and print it as both a number and character
	// `byte` is an alias for uint8. It's used to represent ASCII characters.
	// Hint:
	// var ch byte = 'A'
	// fmt.Printf("byte: %d, char: %c\n", ch, ch)

	_ = fmt.Sprintf // remove this line once you use fmt
}
