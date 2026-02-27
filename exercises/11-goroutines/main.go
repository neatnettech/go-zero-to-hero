// Exercise 11: Goroutines
//
// Learn: go keyword, sync.WaitGroup, sync.Mutex, race conditions
//
// Goroutines are lightweight threads managed by the Go runtime.
// They're incredibly cheap (~2KB stack) — you can spawn millions.
// This is Go's killer feature for building concurrent systems.

package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// === BASIC GOROUTINES ===

	// TODO 1: Launch a goroutine with the `go` keyword
	// go func() {
	//     fmt.Println("Hello from goroutine!")
	// }()
	// time.Sleep(100 * time.Millisecond) // ugly wait — we'll fix this!

	// TODO 2: Launch multiple goroutines
	// for i := 0; i < 5; i++ {
	//     go func(n int) {
	//         fmt.Printf("Goroutine %d\n", n)
	//     }(i)  // IMPORTANT: pass `i` as argument! Otherwise all goroutines share `i`.
	// }
	// time.Sleep(100 * time.Millisecond)

	// === WAITGROUP ===

	// TODO 3: Use sync.WaitGroup to wait for goroutines properly (no Sleep!)
	// var wg sync.WaitGroup
	// for i := 0; i < 5; i++ {
	//     wg.Add(1)
	//     go func(n int) {
	//         defer wg.Done()
	//         fmt.Printf("Worker %d done\n", n)
	//     }(i)
	// }
	// wg.Wait() // blocks until all goroutines call Done()
	// fmt.Println("All workers done!")

	// === RACE CONDITIONS ===

	// TODO 4: Demonstrate a race condition (UNSAFE!)
	// counter := 0
	// var wg2 sync.WaitGroup
	// for i := 0; i < 1000; i++ {
	//     wg2.Add(1)
	//     go func() {
	//         defer wg2.Done()
	//         counter++ // RACE CONDITION: multiple goroutines read/write simultaneously
	//     }()
	// }
	// wg2.Wait()
	// fmt.Println("Counter (unsafe):", counter) // probably not 1000!

	// === MUTEX ===

	// TODO 5: Fix the race condition with sync.Mutex
	// var mu sync.Mutex
	// safeCounter := 0
	// var wg3 sync.WaitGroup
	// for i := 0; i < 1000; i++ {
	//     wg3.Add(1)
	//     go func() {
	//         defer wg3.Done()
	//         mu.Lock()
	//         safeCounter++
	//         mu.Unlock()
	//     }()
	// }
	// wg3.Wait()
	// fmt.Println("Counter (safe):", safeCounter) // always 1000

	// === CHALLENGE ===

	// TODO 6: Simulate concurrent web scraping
	// Create a function `fetchURL(url string) string` that simulates
	// fetching a URL (just sleep 100-500ms and return "Result from <url>").
	// Launch goroutines to "fetch" 5 URLs concurrently and collect results.
	// Use a WaitGroup and a Mutex to safely collect results into a slice.
	//
	// urls := []string{
	//     "https://golang.org",
	//     "https://github.com",
	//     "https://stackoverflow.com",
	//     "https://reddit.com",
	//     "https://news.ycombinator.com",
	// }

	_ = fmt.Println
	_ = time.Second
	_ = sync.WaitGroup{}
}
