// Exercise 16: Generics
//
// Learn: type parameters, constraints, generic functions, generic types
//
// Generics were added in Go 1.18. They let you write functions and types
// that work with ANY type while maintaining type safety.
// Before generics, you'd use interface{}/any and lose type safety.

package main

import (
	"fmt"

	// "golang.org/x/exp/constraints" // uncomment when implementing generic functions
)

// TODO 1: Write a generic Min function
// Works for any ordered type (int, float64, string, etc.)
// func Min[T constraints.Ordered](a, b T) T {
//     if a < b {
//         return a
//     }
//     return b
// }

// TODO 2: Write a generic Contains function for slices
// func Contains[T comparable](slice []T, target T) bool {
//     for _, v := range slice {
//         if v == target {
//             return true
//         }
//     }
//     return false
// }

// TODO 3: Write a generic Map function (like JavaScript's Array.map)
// func Map[T any, U any](slice []T, fn func(T) U) []U {
//     result := make([]U, len(slice))
//     for i, v := range slice {
//         result[i] = fn(v)
//     }
//     return result
// }

// TODO 4: Write a generic Filter function
// func Filter[T any](slice []T, predicate func(T) bool) []T {
//     var result []T
//     for _, v := range slice {
//         if predicate(v) {
//             result = append(result, v)
//         }
//     }
//     return result
// }

// TODO 5: Write a generic Reduce function
// func Reduce[T any, U any](slice []T, initial U, fn func(U, T) U) U {
//     result := initial
//     for _, v := range slice {
//         result = fn(result, v)
//     }
//     return result
// }

// === GENERIC TYPES ===

// TODO 6: Define a generic Stack type
// type Stack[T any] struct {
//     items []T
// }
//
// func (s *Stack[T]) Push(item T) { s.items = append(s.items, item) }
// func (s *Stack[T]) Pop() (T, bool) {
//     var zero T
//     if len(s.items) == 0 {
//         return zero, false
//     }
//     item := s.items[len(s.items)-1]
//     s.items = s.items[:len(s.items)-1]
//     return item, true
// }
// func (s *Stack[T]) Peek() (T, bool) { ... }
// func (s *Stack[T]) Len() int { return len(s.items) }

// === CUSTOM CONSTRAINTS ===

// TODO 7: Define a custom constraint
// type Number interface {
//     ~int | ~int8 | ~int16 | ~int32 | ~int64 |
//     ~float32 | ~float64
// }
//
// func Sum[T Number](nums []T) T {
//     var total T
//     for _, n := range nums {
//         total += n
//     }
//     return total
// }

func main() {
	// Test Min
	// fmt.Println(Min(3, 7))        // 3
	// fmt.Println(Min(3.14, 2.71))  // 2.71
	// fmt.Println(Min("apple", "banana"))  // "apple"

	// Test Contains
	// fmt.Println(Contains([]int{1, 2, 3}, 2))       // true
	// fmt.Println(Contains([]string{"a", "b"}, "c"))  // false

	// Test Map
	// nums := []int{1, 2, 3, 4, 5}
	// doubled := Map(nums, func(n int) int { return n * 2 })
	// fmt.Println("Doubled:", doubled)
	// asStrings := Map(nums, func(n int) string { return fmt.Sprintf("%d", n) })
	// fmt.Println("As strings:", asStrings)

	// Test Filter
	// evens := Filter(nums, func(n int) bool { return n%2 == 0 })
	// fmt.Println("Evens:", evens)

	// Test Reduce
	// sum := Reduce(nums, 0, func(acc, n int) int { return acc + n })
	// fmt.Println("Sum:", sum)

	// Test Stack
	// s := &Stack[int]{}
	// s.Push(1)
	// s.Push(2)
	// s.Push(3)
	// val, _ := s.Pop()
	// fmt.Println("Popped:", val)  // 3
	// fmt.Println("Len:", s.Len()) // 2

	_ = fmt.Println
	// Note: the constraints import is used in the commented-out functions above.
	// Once you uncomment and implement them, the import will be active.
}
