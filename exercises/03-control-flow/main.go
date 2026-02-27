// Exercise 03: Control Flow
//
// Learn: if/else, for loops, switch, range
//
// Go's control flow is clean: no parentheses around conditions,
// braces are required, and `for` is the ONLY loop keyword (no while).

package main

import "fmt"

func main() {
	// === IF / ELSE ===

	// TODO 1: Write an if/else that prints "adult" if age >= 18, else "minor"
	// Note: Go requires braces {} even for single-line bodies.
	// age := 20

	// TODO 2: Use if with a short statement (Go specialty!)
	// You can declare a variable in the if statement itself. It's scoped to the if/else block.
	// if num := 42; num%2 == 0 {
	//     fmt.Println(num, "is even")
	// } else {
	//     fmt.Println(num, "is odd")
	// }

	// === FOR LOOPS ===

	// TODO 3: Classic for loop — print numbers 1 to 5
	// for i := 1; i <= 5; i++ { ... }

	// TODO 4: "While" loop — Go uses `for` with just a condition
	// Print powers of 2 less than 100
	// n := 1
	// for n < 100 { ... }

	// TODO 5: Infinite loop with break
	// Use `for {}` and break when a counter reaches 3

	// === RANGE ===

	// TODO 6: Use `range` to iterate over a slice and print index + value
	// fruits := []string{"apple", "banana", "cherry"}
	// for i, fruit := range fruits { ... }

	// TODO 7: Use range with _ to skip the index
	// for _, fruit := range fruits { ... }

	// === SWITCH ===

	// TODO 8: Write a switch statement for day of week
	// Go switches don't need `break` — they don't fall through by default.
	// day := "Monday"
	// switch day {
	// case "Monday":
	//     fmt.Println("Start of the week")
	// case "Friday":
	//     fmt.Println("TGIF!")
	// default:
	//     fmt.Println("Regular day")
	// }

	// TODO 9: Switch without a condition (acts like if/else chain)
	// score := 85
	// switch {
	// case score >= 90:
	//     fmt.Println("A")
	// case score >= 80:
	//     fmt.Println("B")
	// default:
	//     fmt.Println("C or below")
	// }

	// === CHALLENGE ===

	// TODO 10: FizzBuzz! Print numbers 1-30.
	// - If divisible by 3: print "Fizz"
	// - If divisible by 5: print "Buzz"
	// - If divisible by both: print "FizzBuzz"
	// - Otherwise: print the number

	_ = fmt.Println
}
