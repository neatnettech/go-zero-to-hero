//go:build ignore

package main

import "fmt"

func main() {
	// TODO 1
	var age int = 25
	fmt.Println("Age:", age)

	// TODO 2
	name := "Gopher"
	fmt.Println("Name:", name)

	// TODO 3
	var (
		height    float64 = 1.75
		isStudent bool    = true
	)
	fmt.Printf("Height: %.2f, Student: %t\n", height, isStudent)

	// TODO 4 — Zero values
	var i int
	var f float64
	var b bool
	var s string
	fmt.Printf("int: %d, float64: %f, bool: %t, string: %q\n", i, f, b, s)

	// TODO 5
	const Pi = 3.14159
	fmt.Println("Pi:", Pi)

	// TODO 6
	x := 42
	y := float64(x)
	z := int(3.99) // z == 3 (truncated!)
	fmt.Printf("int->float64: %f, float64->int: %d\n", y, z)

	// TODO 7
	var ch byte = 'A'
	fmt.Printf("byte: %d, char: %c\n", ch, ch)
}
