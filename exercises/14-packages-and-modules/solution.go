//go:build ignore

// This exercise is about understanding packages. The "solution" is the
// multi-package project. Create these files:

// === File: myapp/go.mod ===
// module myapp
// go 1.21

// === File: myapp/mathutil/mathutil.go ===
// package mathutil
//
// func Add(a, b int) int {
//     return a + b
// }
//
// func Multiply(a, b int) int {
//     return a * b
// }
//
// // unexported — only usable within mathutil package
// func helper() int {
//     return 42
// }

// === File: myapp/main.go ===
// package main
//
// import (
//     "fmt"
//     "myapp/mathutil"
// )
//
// func main() {
//     sum := mathutil.Add(3, 5)
//     product := mathutil.Multiply(4, 6)
//     fmt.Println("3 + 5 =", sum)
//     fmt.Println("4 * 6 =", product)
//     // mathutil.helper() // COMPILE ERROR: unexported
// }

package main

import "fmt"

func main() {
	fmt.Println("See the comments above for the multi-package solution!")
}
