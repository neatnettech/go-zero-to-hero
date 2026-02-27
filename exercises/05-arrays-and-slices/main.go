// Exercise 05: Arrays and Slices
//
// Learn: fixed-size arrays, slices (dynamic), append, copy, slice expressions
//
// In Go, arrays have a FIXED size (rarely used directly).
// Slices are the workhorse — dynamic, flexible views over arrays.
// Understanding slices is CRITICAL for Go interviews.

package main

import "fmt"

func main() {
	// === ARRAYS ===

	// TODO 1: Declare an array of 5 integers and print it
	// Arrays in Go have a fixed size that's part of the type: [5]int != [3]int
	// var nums [5]int
	// nums[0] = 10
	// nums[1] = 20
	// fmt.Println("Array:", nums)       // What are nums[2], nums[3], nums[4]?
	// fmt.Println("Length:", len(nums))

	// === SLICES ===

	// TODO 2: Create a slice using a literal and print it
	// Slices are declared like arrays but without a size.
	// fruits := []string{"apple", "banana", "cherry"}
	// fmt.Println(fruits, "len:", len(fruits), "cap:", cap(fruits))

	// TODO 3: Create a slice using make(). make([]T, length, capacity)
	// s := make([]int, 3, 10)
	// fmt.Println(s, "len:", len(s), "cap:", cap(s))

	// TODO 4: Append elements to a slice
	// `append` returns a NEW slice (the original is not modified if capacity is exceeded).
	// s = append(s, 1, 2, 3)
	// fmt.Println("After append:", s)

	// === SLICE EXPRESSIONS ===

	// TODO 5: Create sub-slices using slice expressions [low:high]
	// nums := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	// fmt.Println(nums[2:5])   // elements at index 2, 3, 4
	// fmt.Println(nums[:3])    // first 3 elements
	// fmt.Println(nums[7:])    // from index 7 to end
	// IMPORTANT: sub-slices SHARE the underlying array!

	// TODO 6: Demonstrate that sub-slices share memory
	// a := []int{1, 2, 3, 4, 5}
	// b := a[1:3]  // b is [2, 3]
	// b[0] = 99    // This changes a too!
	// fmt.Println("a:", a)  // What does a look like now?
	// fmt.Println("b:", b)

	// TODO 7: Copy a slice to get an independent copy
	// src := []int{1, 2, 3}
	// dst := make([]int, len(src))
	// copy(dst, src)
	// dst[0] = 99
	// fmt.Println("src:", src)  // unchanged
	// fmt.Println("dst:", dst)

	// === CHALLENGE ===

	// TODO 8: Write a function `removeDuplicates` that takes a sorted slice of ints
	// and returns a new slice with duplicates removed.
	// Input:  [1, 1, 2, 3, 3, 3, 4, 5, 5]
	// Output: [1, 2, 3, 4, 5]

	// TODO 9: Write a function `reverse` that reverses a slice IN PLACE (no new slice).
	// Hint: swap elements from both ends moving inward.
	// Input:  [1, 2, 3, 4, 5]
	// Output: [5, 4, 3, 2, 1]

	_ = fmt.Println
}
