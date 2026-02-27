// Exercise 12: Channels
//
// Learn: unbuffered/buffered channels, directional channels, select, closing
//
// Channels are Go's way for goroutines to COMMUNICATE.
// The Go proverb: "Don't communicate by sharing memory;
// share memory by communicating." — Channels make this possible.

package main

import (
	"fmt"
	"time"
)

func main() {
	// === UNBUFFERED CHANNELS ===

	// TODO 1: Create a channel and send/receive a value
	// Unbuffered channels are SYNCHRONOUS — send blocks until receive is ready.
	// ch := make(chan string)
	// go func() {
	//     ch <- "hello from goroutine" // send
	// }()
	// msg := <-ch // receive (blocks until a value is available)
	// fmt.Println(msg)

	// TODO 2: Use a channel to get a result from a goroutine
	// resultCh := make(chan int)
	// go func() {
	//     sum := 0
	//     for i := 1; i <= 100; i++ {
	//         sum += i
	//     }
	//     resultCh <- sum
	// }()
	// fmt.Println("Sum 1-100:", <-resultCh)

	// === BUFFERED CHANNELS ===

	// TODO 3: Create a buffered channel
	// Buffered channels are ASYNCHRONOUS up to the buffer size.
	// ch := make(chan int, 3) // buffer size 3
	// ch <- 1  // doesn't block
	// ch <- 2  // doesn't block
	// ch <- 3  // doesn't block
	// // ch <- 4  // WOULD block (buffer full)!
	// fmt.Println(<-ch, <-ch, <-ch)

	// === CLOSING CHANNELS AND RANGE ===

	// TODO 4: Close a channel and range over it
	// Closing signals "no more values". Range over a channel reads until closed.
	// ch := make(chan int)
	// go func() {
	//     for i := 0; i < 5; i++ {
	//         ch <- i
	//     }
	//     close(ch)  // MUST close or range will deadlock!
	// }()
	// for val := range ch {
	//     fmt.Println("Received:", val)
	// }

	// === DIRECTIONAL CHANNELS ===

	// TODO 5: Use directional channel types for safety
	// chan<- int = send-only channel
	// <-chan int = receive-only channel
	//
	// func producer(out chan<- int) {
	//     for i := 0; i < 5; i++ { out <- i }
	//     close(out)
	// }
	// func consumer(in <-chan int) {
	//     for val := range in { fmt.Println(val) }
	// }

	// === SELECT ===

	// TODO 6: Use select to handle multiple channels
	// select is like a switch for channel operations — picks whichever is ready.
	// ch1 := make(chan string)
	// ch2 := make(chan string)
	//
	// go func() {
	//     time.Sleep(100 * time.Millisecond)
	//     ch1 <- "one"
	// }()
	// go func() {
	//     time.Sleep(200 * time.Millisecond)
	//     ch2 <- "two"
	// }()
	//
	// for i := 0; i < 2; i++ {
	//     select {
	//     case msg := <-ch1:
	//         fmt.Println("From ch1:", msg)
	//     case msg := <-ch2:
	//         fmt.Println("From ch2:", msg)
	//     }
	// }

	// TODO 7: Use select with a timeout
	// ch := make(chan string)
	// go func() {
	//     time.Sleep(2 * time.Second) // slow operation
	//     ch <- "result"
	// }()
	// select {
	// case msg := <-ch:
	//     fmt.Println("Got:", msg)
	// case <-time.After(500 * time.Millisecond):
	//     fmt.Println("Timed out!")
	// }

	// === CHALLENGE ===

	// TODO 8: Build a simple pipeline
	// Stage 1: generate numbers 1-10
	// Stage 2: square each number
	// Stage 3: print results
	// Each stage runs in its own goroutine, connected by channels.
	//
	// func generate(out chan<- int) { ... close(out) }
	// func square(in <-chan int, out chan<- int) { ... close(out) }
	//
	// nums := make(chan int)
	// squares := make(chan int)
	// go generate(nums)
	// go square(nums, squares)
	// for result := range squares {
	//     fmt.Println(result)
	// }

	_ = fmt.Println
	_ = time.Second
}
