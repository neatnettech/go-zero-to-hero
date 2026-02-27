//go:build ignore

package main

import "fmt"

// TODO 1
type Person struct {
	Name  string
	Age   int
	Email string
}

// TODO 2
func NewPerson(name string, age int, email string) *Person {
	if age < 0 {
		age = 0
	}
	return &Person{
		Name:  name,
		Age:   age,
		Email: email,
	}
}

// TODO 3
func (p Person) String() string {
	return fmt.Sprintf("%s (age %d, %s)", p.Name, p.Age, p.Email)
}

// TODO 4
type Address struct {
	Street  string
	City    string
	Country string
}

// TODO 5
type Employee struct {
	Person
	Address
	Company string
	Salary  float64
}

// TODO 7
type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func main() {
	p1 := Person{Name: "Alice", Age: 30, Email: "alice@example.com"}
	fmt.Println(p1)

	p2 := Person{"Bob", 25, "bob@example.com"}
	fmt.Println(p2)

	p3 := NewPerson("Carol", 35, "carol@example.com")
	fmt.Println(p3)

	emp := Employee{
		Person:  Person{Name: "Dave", Age: 28, Email: "dave@corp.com"},
		Address: Address{Street: "123 Main St", City: "NYC", Country: "USA"},
		Company: "Gopher Inc",
		Salary:  95000,
	}
	fmt.Println(emp.Name)
	fmt.Println(emp.City)
	fmt.Println(emp.Company)
	fmt.Printf("Salary: $%.2f\n", emp.Salary)

	// Anonymous struct
	point := struct {
		X, Y int
	}{X: 10, Y: 20}
	fmt.Println("Point:", point)

	// Challenge
	r := Rectangle{Width: 10, Height: 5}
	fmt.Printf("Rectangle: %.0fx%.0f, Area: %.1f, Perimeter: %.1f\n",
		r.Width, r.Height, r.Area(), r.Perimeter())
}
