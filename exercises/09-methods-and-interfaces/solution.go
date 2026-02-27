//go:build ignore

package main

import (
	"fmt"
	"math"
	"strings"
)

// TODO 1
type Shape interface {
	Area() float64
	Perimeter() float64
}

// TODO 2
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }
func (c Circle) String() string     { return fmt.Sprintf("Circle(r=%.2f)", c.Radius) }

// TODO 3
type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

// TODO 4
func printShapeInfo(s Shape) {
	fmt.Printf("Type: %T, Area: %.2f, Perimeter: %.2f\n", s, s.Area(), s.Perimeter())
}

// TODO 7
func describeShape(s Shape) string {
	switch v := s.(type) {
	case Circle:
		return fmt.Sprintf("Circle with radius %.2f", v.Radius)
	case Rectangle:
		return fmt.Sprintf("Rectangle %.0fx%.0f", v.Width, v.Height)
	default:
		return "Unknown shape"
	}
}

// TODO 9
type Writer interface {
	Write(data []byte) (int, error)
}

type ConsoleWriter struct{}

func (cw ConsoleWriter) Write(data []byte) (int, error) {
	n, err := fmt.Print(string(data))
	return n, err
}

type UpperCaseWriter struct{}

func (uw UpperCaseWriter) Write(data []byte) (int, error) {
	upper := strings.ToUpper(string(data))
	n, err := fmt.Print(upper)
	return n, err
}

func main() {
	c := Circle{Radius: 5}
	r := Rectangle{Width: 10, Height: 5}

	printShapeInfo(c)
	printShapeInfo(r)

	shapes := []Shape{c, r, Circle{Radius: 3}}
	totalArea := 0.0
	for _, s := range shapes {
		totalArea += s.Area()
	}
	fmt.Printf("Total area: %.2f\n", totalArea)

	// Type assertion
	var s Shape = Circle{Radius: 5}
	circle, ok := s.(Circle)
	if ok {
		fmt.Println("It's a circle with radius", circle.Radius)
	}

	// Type switch
	for _, shape := range shapes {
		fmt.Println(describeShape(shape))
	}

	// Empty interface
	var things []any
	things = append(things, 42, "hello", true, Circle{Radius: 1})
	for _, t := range things {
		fmt.Printf("Value: %v, Type: %T\n", t, t)
	}

	// Writers
	cw := ConsoleWriter{}
	cw.Write([]byte("Hello from ConsoleWriter\n"))

	uw := UpperCaseWriter{}
	uw.Write([]byte("Hello from UpperCaseWriter\n"))
}
