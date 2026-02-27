//go:build ignore

package main

import (
	"fmt"
	"strings"
)

func wordCount(s string) map[string]int {
	counts := make(map[string]int)
	for _, word := range strings.Fields(s) {
		counts[word]++
	}
	return counts
}

func invertMap(m map[string]int) map[int]string {
	inverted := make(map[int]string)
	for k, v := range m {
		inverted[v] = k
	}
	return inverted
}

func main() {
	// TODO 1
	ages := map[string]int{
		"Alice": 30,
		"Bob":   25,
		"Carol": 35,
	}
	fmt.Println(ages)

	// TODO 2
	scores := make(map[string]int)

	// TODO 3
	scores["math"] = 95
	scores["english"] = 88
	scores["math"] = 97
	fmt.Println(scores)

	// TODO 4
	val, ok := ages["Alice"]
	if ok {
		fmt.Println("Alice is", val)
	}
	val2, ok2 := ages["David"]
	fmt.Println("David:", val2, "exists:", ok2) // val2 is 0 (zero value)

	// TODO 5
	delete(ages, "Bob")
	fmt.Println("After delete:", ages)

	// TODO 6
	for name, age := range ages {
		fmt.Printf("%s is %d years old\n", name, age)
	}

	// TODO 7
	text := "the quick brown fox jumps over the lazy fox"
	fmt.Println("Word count:", wordCount(text))

	// TODO 8
	original := map[string]int{"a": 1, "b": 2, "c": 3}
	fmt.Println("Inverted:", invertMap(original))
}
