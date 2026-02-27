//go:build ignore

package main

import "fmt"

func removeDuplicates(nums []int) []int {
	if len(nums) == 0 {
		return nums
	}
	result := []int{nums[0]}
	for i := 1; i < len(nums); i++ {
		if nums[i] != nums[i-1] {
			result = append(result, nums[i])
		}
	}
	return result
}

func reverse(nums []int) {
	for i, j := 0, len(nums)-1; i < j; i, j = i+1, j-1 {
		nums[i], nums[j] = nums[j], nums[i]
	}
}

func main() {
	// TODO 1
	var nums [5]int
	nums[0] = 10
	nums[1] = 20
	fmt.Println("Array:", nums)
	fmt.Println("Length:", len(nums))

	// TODO 2
	fruits := []string{"apple", "banana", "cherry"}
	fmt.Println(fruits, "len:", len(fruits), "cap:", cap(fruits))

	// TODO 3
	s := make([]int, 3, 10)
	fmt.Println(s, "len:", len(s), "cap:", cap(s))

	// TODO 4
	s = append(s, 1, 2, 3)
	fmt.Println("After append:", s)

	// TODO 5
	n := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Println(n[2:5])
	fmt.Println(n[:3])
	fmt.Println(n[7:])

	// TODO 6
	a := []int{1, 2, 3, 4, 5}
	b := a[1:3]
	b[0] = 99
	fmt.Println("a:", a) // [1, 99, 3, 4, 5]
	fmt.Println("b:", b) // [99, 3]

	// TODO 7
	src := []int{1, 2, 3}
	dst := make([]int, len(src))
	copy(dst, src)
	dst[0] = 99
	fmt.Println("src:", src) // [1, 2, 3]
	fmt.Println("dst:", dst) // [99, 2, 3]

	// TODO 8
	sorted := []int{1, 1, 2, 3, 3, 3, 4, 5, 5}
	fmt.Println("Deduplicated:", removeDuplicates(sorted))

	// TODO 9
	toReverse := []int{1, 2, 3, 4, 5}
	reverse(toReverse)
	fmt.Println("Reversed:", toReverse)
}
