//go:build ignore

package main

import (
	"fmt"
	"time"
)

// TODO 5
func producer(out chan<- int) {
	for i := 0; i < 5; i++ {
		out <- i
	}
	close(out)
}

func consumer(in <-chan int) {
	for val := range in {
		fmt.Println("Consumer got:", val)
	}
}

// TODO 8
func generate(out chan<- int) {
	for i := 1; i <= 10; i++ {
		out <- i
	}
	close(out)
}

func square(in <-chan int, out chan<- int) {
	for n := range in {
		out <- n * n
	}
	close(out)
}

func main() {
	// TODO 1
	ch := make(chan string)
	go func() {
		ch <- "hello from goroutine"
	}()
	msg := <-ch
	fmt.Println(msg)

	// TODO 2
	resultCh := make(chan int)
	go func() {
		sum := 0
		for i := 1; i <= 100; i++ {
			sum += i
		}
		resultCh <- sum
	}()
	fmt.Println("Sum 1-100:", <-resultCh)

	// TODO 3
	bch := make(chan int, 3)
	bch <- 1
	bch <- 2
	bch <- 3
	fmt.Println(<-bch, <-bch, <-bch)

	// TODO 4
	intCh := make(chan int)
	go func() {
		for i := 0; i < 5; i++ {
			intCh <- i
		}
		close(intCh)
	}()
	for val := range intCh {
		fmt.Println("Received:", val)
	}

	// TODO 5
	fmt.Println("\n--- Directional Channels ---")
	pipe := make(chan int)
	go producer(pipe)
	consumer(pipe)

	// TODO 6
	fmt.Println("\n--- Select ---")
	ch1 := make(chan string)
	ch2 := make(chan string)
	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "one"
	}()
	go func() {
		time.Sleep(200 * time.Millisecond)
		ch2 <- "two"
	}()
	for i := 0; i < 2; i++ {
		select {
		case msg := <-ch1:
			fmt.Println("From ch1:", msg)
		case msg := <-ch2:
			fmt.Println("From ch2:", msg)
		}
	}

	// TODO 7
	fmt.Println("\n--- Timeout ---")
	slowCh := make(chan string)
	go func() {
		time.Sleep(2 * time.Second)
		slowCh <- "result"
	}()
	select {
	case msg := <-slowCh:
		fmt.Println("Got:", msg)
	case <-time.After(500 * time.Millisecond):
		fmt.Println("Timed out!")
	}

	// TODO 8
	fmt.Println("\n--- Pipeline ---")
	nums := make(chan int)
	squares := make(chan int)
	go generate(nums)
	go square(nums, squares)
	for result := range squares {
		fmt.Println(result)
	}
}
