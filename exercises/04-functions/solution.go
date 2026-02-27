//go:build ignore

package main

import "fmt"

// TODO 1
func greet(name string) string {
	return fmt.Sprintf("Hello, %s! Welcome to Go.", name)
}

// TODO 2
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	return a / b, nil
}

// TODO 3
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// TODO 4
func apply(nums []int, fn func(int) int) []int {
	result := make([]int, len(nums))
	for i, n := range nums {
		result[i] = fn(n)
	}
	return result
}

// TODO 5
func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// TODO 6
func compose(f, g func(int) int) func(int) int {
	return func(x int) int {
		return f(g(x))
	}
}

func main() {
	fmt.Println(greet("Gopher"))

	result, err := divide(10, 3)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("10 / 3 = %.2f\n", result)
	}
	_, err2 := divide(10, 0)
	fmt.Println("Error:", err2)

	fmt.Println("Sum:", sum(1, 2, 3, 4, 5))
	nums := []int{10, 20, 30}
	fmt.Println("Sum:", sum(nums...))

	numbers := []int{1, 2, 3, 4, 5}
	doubled := apply(numbers, func(n int) int { return n * 2 })
	fmt.Println("Doubled:", doubled)

	c := counter()
	fmt.Println(c()) // 1
	fmt.Println(c()) // 2
	fmt.Println(c()) // 3

	double := func(x int) int { return x * 2 }
	addOne := func(x int) int { return x + 1 }
	doubleThenAdd := compose(addOne, double)
	fmt.Println("compose(addOne, double)(5) =", doubleThenAdd(5)) // 11
}
