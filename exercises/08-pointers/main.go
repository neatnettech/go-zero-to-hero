// Exercise 08: Pointers
//
// Learn: & (address-of), * (dereference), pointer receivers, nil pointers
//
// Pointers let you share data efficiently and modify values in-place.
// Go has pointers but NO pointer arithmetic (unlike C). This makes them safer.
// Understanding value vs pointer semantics is critical for Go interviews.

package main

import "fmt"

// TODO 4: Write a function that modifies a value through a pointer
// func double(n *int) {
//     *n = *n * 2
// }

// TODO 5: Define a Counter struct and show value vs pointer receiver
// type Counter struct {
//     Value int
// }
//
// Value receiver — gets a COPY, doesn't modify the original:
// func (c Counter) PeekValue() int { return c.Value }
//
// Pointer receiver — modifies the original:
// func (c *Counter) Increment() { c.Value++ }

func main() {
	// === BASICS ===

	// TODO 1: Create a variable, get its pointer, and print both
	// x := 42
	// p := &x          // p is a *int (pointer to int)
	// fmt.Println("Value:", x)
	// fmt.Println("Address:", p)
	// fmt.Println("Dereferenced:", *p)  // *p reads the value at the address

	// TODO 2: Modify a value through its pointer
	// *p = 100
	// fmt.Println("x after modification:", x)  // x is now 100!

	// TODO 3: Create a pointer with `new` (allocates zeroed memory)
	// np := new(int)     // np is *int, points to 0
	// fmt.Println("new(int):", *np)
	// *np = 7
	// fmt.Println("after assignment:", *np)

	// Test TODO 4
	// val := 10
	// double(&val)
	// fmt.Println("After double:", val)  // 20

	// Test TODO 5
	// c := Counter{Value: 0}
	// c.Increment()
	// c.Increment()
	// c.Increment()
	// fmt.Println("Counter:", c.PeekValue())  // 3

	// === NIL POINTERS ===

	// TODO 6: Demonstrate nil pointer handling
	// var ptr *int  // uninitialized pointer is nil
	// fmt.Println("Is nil:", ptr == nil)
	// Always check for nil before dereferencing!
	// if ptr != nil {
	//     fmt.Println(*ptr)
	// } else {
	//     fmt.Println("Pointer is nil, cannot dereference")
	// }

	// === CHALLENGE ===

	// TODO 7: Write a `swap` function that swaps two integers using pointers
	// func swap(a, b *int) { ... }
	// x, y := 10, 20
	// swap(&x, &y)
	// fmt.Println(x, y) // 20, 10

	// TODO 8: Write a linked list node struct and create a 3-node list
	// type Node struct {
	//     Value int
	//     Next  *Node
	// }
	// Create: 1 -> 2 -> 3 -> nil
	// Print all values by walking the list

	_ = fmt.Println
}
