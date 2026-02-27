// Exercise 13: Concurrency Patterns
//
// Learn: worker pools, fan-in/fan-out, context for cancellation
//
// These patterns come up constantly in Go interviews and real-world code.
// Understanding them separates junior from senior Go developers.

package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// === WORKER POOL ===

// TODO 1: Implement a worker pool
// Workers read jobs from a shared channel and send results to another channel.
// This is THE most common Go concurrency pattern.
//
// func worker(id int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
//     defer wg.Done()
//     for job := range jobs {
//         fmt.Printf("Worker %d processing job %d\n", id, job)
//         time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond) // simulate work
//         results <- job * 2
//     }
// }

// === FAN-OUT / FAN-IN ===

// TODO 2: Fan-out — distribute work across multiple goroutines
// TODO 3: Fan-in — merge results from multiple channels into one
//
// func fanIn(channels ...<-chan int) <-chan int {
//     var wg sync.WaitGroup
//     merged := make(chan int)
//     for _, ch := range channels {
//         wg.Add(1)
//         go func(c <-chan int) {
//             defer wg.Done()
//             for val := range c {
//                 merged <- val
//             }
//         }(ch)
//     }
//     go func() {
//         wg.Wait()
//         close(merged)
//     }()
//     return merged
// }

// === CONTEXT ===

// TODO 4: Use context for cancellation
// Context lets a parent signal children to stop work.
//
// func longRunningTask(ctx context.Context, id int) {
//     for {
//         select {
//         case <-ctx.Done():
//             fmt.Printf("Task %d cancelled: %v\n", id, ctx.Err())
//             return
//         default:
//             fmt.Printf("Task %d working...\n", id)
//             time.Sleep(200 * time.Millisecond)
//         }
//     }
// }

// TODO 5: Use context with timeout
// func fetchWithTimeout(ctx context.Context, url string) (string, error) {
//     resultCh := make(chan string, 1)
//     go func() {
//         time.Sleep(time.Duration(rand.Intn(500)) * time.Millisecond) // simulate fetch
//         resultCh <- fmt.Sprintf("Data from %s", url)
//     }()
//     select {
//     case result := <-resultCh:
//         return result, nil
//     case <-ctx.Done():
//         return "", ctx.Err()
//     }
// }

func main() {
	// === Test Worker Pool ===
	// TODO 1: Create 3 workers processing 10 jobs
	// jobs := make(chan int, 10)
	// results := make(chan int, 10)
	// var wg sync.WaitGroup
	// for w := 1; w <= 3; w++ {
	//     wg.Add(1)
	//     go worker(w, jobs, results, &wg)
	// }
	// for j := 1; j <= 10; j++ {
	//     jobs <- j
	// }
	// close(jobs)
	// go func() {
	//     wg.Wait()
	//     close(results)
	// }()
	// for r := range results {
	//     fmt.Println("Result:", r)
	// }

	// === Test Context Cancellation ===
	// TODO 4: Cancel tasks after 500ms
	// ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	// defer cancel()
	// var wg2 sync.WaitGroup
	// for i := 1; i <= 3; i++ {
	//     wg2.Add(1)
	//     go func(id int) {
	//         defer wg2.Done()
	//         longRunningTask(ctx, id)
	//     }(i)
	// }
	// wg2.Wait()
	// fmt.Println("All tasks done")

	// === Test Fetch with Timeout ===
	// ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	// defer cancel()
	// result, err := fetchWithTimeout(ctx, "https://example.com")
	// if err != nil {
	//     fmt.Println("Fetch error:", err)
	// } else {
	//     fmt.Println("Fetch result:", result)
	// }

	_ = fmt.Println
	_ = rand.Intn
	_ = time.Second
	_ = sync.WaitGroup{}
	_ = context.Background
}
