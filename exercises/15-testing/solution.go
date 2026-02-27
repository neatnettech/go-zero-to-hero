//go:build ignore

package main

import "fmt"

func Add(a, b int) int {
	return a + b
}

func IsEven(n int) bool {
	return n%2 == 0
}

func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func Fibonacci(n int) int {
	if n <= 0 {
		return 0
	}
	if n == 1 {
		return 1
	}
	a, b := 0, 1
	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}
	return b
}

func main() {
	fmt.Println("Add(2, 3) =", Add(2, 3))
	fmt.Println("IsEven(4) =", IsEven(4))
	fmt.Println("Reverse(\"hello\") =", Reverse("hello"))
	fmt.Println("Fibonacci(10) =", Fibonacci(10))
}
