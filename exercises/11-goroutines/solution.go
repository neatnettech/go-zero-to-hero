//go:build ignore

package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func fetchURL(url string) string {
	delay := time.Duration(100+rand.Intn(400)) * time.Millisecond
	time.Sleep(delay)
	return fmt.Sprintf("Result from %s (took %v)", url, delay)
}

func main() {
	// TODO 1
	go func() {
		fmt.Println("Hello from goroutine!")
	}()
	time.Sleep(100 * time.Millisecond)

	// TODO 2
	for i := 0; i < 5; i++ {
		go func(n int) {
			fmt.Printf("Goroutine %d\n", n)
		}(i)
	}
	time.Sleep(100 * time.Millisecond)

	fmt.Println("\n--- WaitGroup ---")
	// TODO 3
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			fmt.Printf("Worker %d done\n", n)
		}(i)
	}
	wg.Wait()
	fmt.Println("All workers done!")

	fmt.Println("\n--- Race Condition ---")
	// TODO 4
	counter := 0
	var wg2 sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			counter++
		}()
	}
	wg2.Wait()
	fmt.Println("Counter (unsafe):", counter)

	fmt.Println("\n--- Mutex ---")
	// TODO 5
	var mu sync.Mutex
	safeCounter := 0
	var wg3 sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg3.Add(1)
		go func() {
			defer wg3.Done()
			mu.Lock()
			safeCounter++
			mu.Unlock()
		}()
	}
	wg3.Wait()
	fmt.Println("Counter (safe):", safeCounter)

	fmt.Println("\n--- Concurrent Fetch ---")
	// TODO 6
	urls := []string{
		"https://golang.org",
		"https://github.com",
		"https://stackoverflow.com",
		"https://reddit.com",
		"https://news.ycombinator.com",
	}

	var results []string
	var mu2 sync.Mutex
	var wg4 sync.WaitGroup

	start := time.Now()
	for _, url := range urls {
		wg4.Add(1)
		go func(u string) {
			defer wg4.Done()
			result := fetchURL(u)
			mu2.Lock()
			results = append(results, result)
			mu2.Unlock()
		}(url)
	}
	wg4.Wait()
	elapsed := time.Since(start)

	for _, r := range results {
		fmt.Println(r)
	}
	fmt.Printf("All fetches completed in %v (concurrent!)\n", elapsed)
}
