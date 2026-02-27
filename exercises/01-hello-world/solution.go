//go:build ignore

// Solution for Exercise 01: Hello World

package main

import "fmt"

func main() {
	// TODO 2
	fmt.Println("Hello, World!")

	// TODO 3
	fmt.Printf("My name is %s\n", "Gopher")

	// TODO 4
	language := "Go"
	fmt.Println("I'm learning", language)

	// TODO 5
	reason := fmt.Sprintf("I'm learning %s because it's fast, simple, and great for backends!", language)
	fmt.Println(reason)
}
