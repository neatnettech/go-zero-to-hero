// Exercise 07: Structs
//
// Learn: defining structs, fields, constructors, embedding, anonymous structs
//
// Structs are Go's way of defining custom types. Go doesn't have classes —
// structs + methods replace OOP. This is a fundamental shift if you come
// from Java/Python/TypeScript.

package main

import "fmt"

// TODO 1: Define a `Person` struct with fields: Name (string), Age (int), Email (string)
// type Person struct { ... }

// TODO 2: Define a constructor function `NewPerson`
// Go convention: constructors are functions named New<Type> that return a pointer.
// func NewPerson(name string, age int, email string) *Person { ... }
// Validate: if age < 0, set it to 0

// TODO 3: Add a String() method so Person implements fmt.Stringer
// This controls how your struct is printed with fmt.Println.
// func (p Person) String() string { ... }

// TODO 4: Define an `Address` struct with: Street, City, Country (all string)
// type Address struct { ... }

// TODO 5: Define an `Employee` struct that EMBEDS Person and Address
// Embedding = composition over inheritance. Employee "has a" Person.
// type Employee struct {
//     Person            // embedded (not a named field)
//     Address           // embedded
//     Company  string
//     Salary   float64
// }

func main() {
	// Test TODO 1: Create a Person using a struct literal
	// p1 := Person{Name: "Alice", Age: 30, Email: "alice@example.com"}
	// fmt.Println(p1)

	// Test TODO 1: Create with positional args (fragile, avoid in production)
	// p2 := Person{"Bob", 25, "bob@example.com"}
	// fmt.Println(p2)

	// Test TODO 2: Use the constructor
	// p3 := NewPerson("Carol", 35, "carol@example.com")
	// fmt.Println(p3)  // note: p3 is a *Person (pointer)

	// Test TODO 5: Create an Employee
	// emp := Employee{
	//     Person:  Person{Name: "Dave", Age: 28, Email: "dave@corp.com"},
	//     Address: Address{Street: "123 Main St", City: "NYC", Country: "USA"},
	//     Company: "Gopher Inc",
	//     Salary:  95000,
	// }
	// fmt.Println(emp.Name)    // accessed directly thanks to embedding!
	// fmt.Println(emp.City)    // also promoted from Address
	// fmt.Println(emp.Company)
	// fmt.Printf("Salary: $%.2f\n", emp.Salary)

	// === ANONYMOUS STRUCTS ===

	// TODO 6: Create an anonymous struct (useful for one-off data, test fixtures)
	// point := struct {
	//     X, Y int
	// }{X: 10, Y: 20}
	// fmt.Println("Point:", point)

	// === CHALLENGE ===

	// TODO 7: Define a `Rectangle` struct with Width, Height float64.
	// Add methods: Area() float64, Perimeter() float64
	// Create a few rectangles and print their areas and perimeters.

	_ = fmt.Println
}
