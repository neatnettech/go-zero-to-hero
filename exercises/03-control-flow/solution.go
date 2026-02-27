//go:build ignore

package main

import "fmt"

func main() {
	// TODO 1
	age := 20
	if age >= 18 {
		fmt.Println("adult")
	} else {
		fmt.Println("minor")
	}

	// TODO 2
	if num := 42; num%2 == 0 {
		fmt.Println(num, "is even")
	} else {
		fmt.Println(num, "is odd")
	}

	// TODO 3
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}

	// TODO 4
	n := 1
	for n < 100 {
		fmt.Println(n)
		n *= 2
	}

	// TODO 5
	count := 0
	for {
		if count >= 3 {
			break
		}
		fmt.Println("loop:", count)
		count++
	}

	// TODO 6
	fruits := []string{"apple", "banana", "cherry"}
	for i, fruit := range fruits {
		fmt.Printf("%d: %s\n", i, fruit)
	}

	// TODO 7
	for _, fruit := range fruits {
		fmt.Println(fruit)
	}

	// TODO 8
	day := "Monday"
	switch day {
	case "Monday":
		fmt.Println("Start of the week")
	case "Friday":
		fmt.Println("TGIF!")
	default:
		fmt.Println("Regular day")
	}

	// TODO 9
	score := 85
	switch {
	case score >= 90:
		fmt.Println("A")
	case score >= 80:
		fmt.Println("B")
	default:
		fmt.Println("C or below")
	}

	// TODO 10 — FizzBuzz
	for i := 1; i <= 30; i++ {
		switch {
		case i%15 == 0:
			fmt.Println("FizzBuzz")
		case i%3 == 0:
			fmt.Println("Fizz")
		case i%5 == 0:
			fmt.Println("Buzz")
		default:
			fmt.Println(i)
		}
	}
}
