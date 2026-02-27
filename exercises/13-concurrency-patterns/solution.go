//go:build ignore

package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func worker(id int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		fmt.Printf("Worker %d processing job %d\n", id, job)
		time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
		results <- job * 2
	}
}

func fanIn(channels ...<-chan int) <-chan int {
	var wg sync.WaitGroup
	merged := make(chan int)
	for _, ch := range channels {
		wg.Add(1)
		go func(c <-chan int) {
			defer wg.Done()
			for val := range c {
				merged <- val
			}
		}(ch)
	}
	go func() {
		wg.Wait()
		close(merged)
	}()
	return merged
}

func longRunningTask(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Task %d cancelled: %v\n", id, ctx.Err())
			return
		default:
			fmt.Printf("Task %d working...\n", id)
			time.Sleep(200 * time.Millisecond)
		}
	}
}

func fetchWithTimeout(ctx context.Context, url string) (string, error) {
	resultCh := make(chan string, 1)
	go func() {
		time.Sleep(time.Duration(rand.Intn(500)) * time.Millisecond)
		resultCh <- fmt.Sprintf("Data from %s", url)
	}()
	select {
	case result := <-resultCh:
		return result, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func main() {
	// Worker Pool
	fmt.Println("=== Worker Pool ===")
	jobs := make(chan int, 10)
	results := make(chan int, 10)
	var wg sync.WaitGroup
	for w := 1; w <= 3; w++ {
		wg.Add(1)
		go worker(w, jobs, results, &wg)
	}
	for j := 1; j <= 10; j++ {
		jobs <- j
	}
	close(jobs)
	go func() {
		wg.Wait()
		close(results)
	}()
	for r := range results {
		fmt.Println("Result:", r)
	}

	// Fan-in
	fmt.Println("\n=== Fan-In ===")
	ch1 := make(chan int)
	ch2 := make(chan int)
	go func() {
		for i := 0; i < 3; i++ {
			ch1 <- i
		}
		close(ch1)
	}()
	go func() {
		for i := 10; i < 13; i++ {
			ch2 <- i
		}
		close(ch2)
	}()
	for val := range fanIn(ch1, ch2) {
		fmt.Println("Fan-in:", val)
	}

	// Context cancellation
	fmt.Println("\n=== Context Cancellation ===")
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	var wg2 sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg2.Add(1)
		go func(id int) {
			defer wg2.Done()
			longRunningTask(ctx, id)
		}(i)
	}
	wg2.Wait()
	fmt.Println("All tasks done")

	// Fetch with timeout
	fmt.Println("\n=== Fetch with Timeout ===")
	ctx2, cancel2 := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel2()
	result, err := fetchWithTimeout(ctx2, "https://example.com")
	if err != nil {
		fmt.Println("Fetch error:", err)
	} else {
		fmt.Println("Fetch result:", result)
	}
}
