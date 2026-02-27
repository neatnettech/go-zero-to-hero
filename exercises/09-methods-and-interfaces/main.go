// Exercise 09: Methods and Interfaces
//
// Learn: method receivers, interfaces, implicit implementation, type assertions,
//        empty interface, common interfaces (Stringer, error)
//
// Interfaces are Go's most powerful abstraction. They're IMPLICIT —
// a type satisfies an interface just by having the right methods.
// No "implements" keyword needed. This enables incredible flexibility.

package main

import (
	"fmt"
	"math"
)

// TODO 1: Define a Shape interface with Area() and Perimeter() methods
// type Shape interface {
//     Area() float64
//     Perimeter() float64
// }

// TODO 2: Define Circle struct (Radius float64) that implements Shape
// type Circle struct { Radius float64 }
// func (c Circle) Area() float64 { ... }
// func (c Circle) Perimeter() float64 { ... }

// TODO 3: Define Rectangle struct (Width, Height float64) that implements Shape
// type Rectangle struct { Width, Height float64 }
// func (r Rectangle) Area() float64 { ... }
// func (r Rectangle) Perimeter() float64 { ... }

// TODO 4: Write a function that works with ANY Shape
// This is the power of interfaces — write code once, works for all shapes.
// func printShapeInfo(s Shape) {
//     fmt.Printf("Type: %T, Area: %.2f, Perimeter: %.2f\n", s, s.Area(), s.Perimeter())
// }

// TODO 5: Define a Stringer for Circle (so fmt.Println prints nicely)
// func (c Circle) String() string {
//     return fmt.Sprintf("Circle(r=%.2f)", c.Radius)
// }

func main() {
	// Test shapes
	// c := Circle{Radius: 5}
	// r := Rectangle{Width: 10, Height: 5}
	//
	// printShapeInfo(c)
	// printShapeInfo(r)
	//
	// // Slice of interfaces — polymorphism!
	// shapes := []Shape{c, r, Circle{Radius: 3}}
	// totalArea := 0.0
	// for _, s := range shapes {
	//     totalArea += s.Area()
	// }
	// fmt.Printf("Total area: %.2f\n", totalArea)

	// === TYPE ASSERTIONS ===

	// TODO 6: Use type assertion to get the concrete type back
	// var s Shape = Circle{Radius: 5}
	// circle, ok := s.(Circle)       // "comma ok" pattern
	// if ok {
	//     fmt.Println("It's a circle with radius", circle.Radius)
	// }

	// TODO 7: Use a type switch
	// func describeShape(s Shape) string {
	//     switch v := s.(type) {
	//     case Circle:
	//         return fmt.Sprintf("Circle with radius %.2f", v.Radius)
	//     case Rectangle:
	//         return fmt.Sprintf("Rectangle %0.fx%.0f", v.Width, v.Height)
	//     default:
	//         return "Unknown shape"
	//     }
	// }

	// === EMPTY INTERFACE ===

	// TODO 8: Demonstrate `any` (alias for interface{})
	// `any` can hold ANY value. Used sparingly — prefer typed interfaces.
	// var things []any
	// things = append(things, 42, "hello", true, Circle{Radius: 1})
	// for _, t := range things {
	//     fmt.Printf("Value: %v, Type: %T\n", t, t)
	// }

	// === CHALLENGE ===

	// TODO 9: Define a `Writer` interface with Write(data []byte) (int, error)
	// Implement it for:
	// - ConsoleWriter: prints to stdout
	// - UpperCaseWriter: converts to uppercase and prints
	// This mirrors the real io.Writer interface — the most important interface in Go.

	_ = fmt.Println
	_ = math.Pi
}
