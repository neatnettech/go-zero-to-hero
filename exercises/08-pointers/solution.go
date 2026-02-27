//go:build ignore

package main

import "fmt"

func double(n *int) {
	*n = *n * 2
}

type Counter struct {
	Value int
}

func (c Counter) PeekValue() int { return c.Value }
func (c *Counter) Increment()    { c.Value++ }

func swap(a, b *int) {
	*a, *b = *b, *a
}

type Node struct {
	Value int
	Next  *Node
}

func main() {
	// TODO 1
	x := 42
	p := &x
	fmt.Println("Value:", x)
	fmt.Println("Address:", p)
	fmt.Println("Dereferenced:", *p)

	// TODO 2
	*p = 100
	fmt.Println("x after modification:", x)

	// TODO 3
	np := new(int)
	fmt.Println("new(int):", *np)
	*np = 7
	fmt.Println("after assignment:", *np)

	// TODO 4
	val := 10
	double(&val)
	fmt.Println("After double:", val)

	// TODO 5
	c := Counter{Value: 0}
	c.Increment()
	c.Increment()
	c.Increment()
	fmt.Println("Counter:", c.PeekValue())

	// TODO 6
	var ptr *int
	fmt.Println("Is nil:", ptr == nil)
	if ptr != nil {
		fmt.Println(*ptr)
	} else {
		fmt.Println("Pointer is nil, cannot dereference")
	}

	// TODO 7
	a, b := 10, 20
	swap(&a, &b)
	fmt.Println("After swap:", a, b)

	// TODO 8
	n3 := &Node{Value: 3, Next: nil}
	n2 := &Node{Value: 2, Next: n3}
	n1 := &Node{Value: 1, Next: n2}

	fmt.Print("Linked list: ")
	for current := n1; current != nil; current = current.Next {
		fmt.Print(current.Value)
		if current.Next != nil {
			fmt.Print(" -> ")
		}
	}
	fmt.Println(" -> nil")
}
