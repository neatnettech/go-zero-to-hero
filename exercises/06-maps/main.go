// Exercise 06: Maps
//
// Learn: creating maps, CRUD operations, checking existence, iterating
//
// Maps are Go's hash table / dictionary. Key-value pairs with O(1) average lookup.
// Map keys must be comparable (==). Slices CANNOT be map keys, but arrays can.

package main

import "fmt"

func main() {
	// === CREATING MAPS ===

	// TODO 1: Create a map using a literal
	// ages := map[string]int{
	//     "Alice": 30,
	//     "Bob":   25,
	//     "Carol": 35,
	// }
	// fmt.Println(ages)

	// TODO 2: Create an empty map using make
	// scores := make(map[string]int)

	// === CRUD OPERATIONS ===

	// TODO 3: Add and update entries
	// scores["math"] = 95
	// scores["english"] = 88
	// scores["math"] = 97  // update
	// fmt.Println(scores)

	// TODO 4: Read a value and check if a key exists
	// The "comma ok" idiom is essential Go knowledge!
	// val, ok := ages["Alice"]
	// if ok {
	//     fmt.Println("Alice is", val)
	// }
	// val2, ok2 := ages["David"]
	// fmt.Println("David:", val2, "exists:", ok2)  // What is val2 for missing key?

	// TODO 5: Delete an entry
	// delete(ages, "Bob")
	// fmt.Println("After delete:", ages)

	// === ITERATION ===

	// TODO 6: Iterate over a map with range
	// WARNING: Map iteration order is NOT guaranteed in Go!
	// for name, age := range ages { ... }

	// === CHALLENGE ===

	// TODO 7: Write a function `wordCount` that takes a string and returns
	// a map[string]int with the count of each word.
	// Hint: use strings.Fields() to split by whitespace
	// Input:  "the quick brown fox jumps over the lazy fox"
	// Output: map[brown:1 fox:2 jumps:1 lazy:1 over:1 quick:1 the:2]

	// TODO 8: Write a function `invertMap` that swaps keys and values.
	// func invertMap(m map[string]int) map[int]string
	// Input:  {"a": 1, "b": 2}
	// Output: {1: "a", 2: "b"}

	_ = fmt.Println
}
