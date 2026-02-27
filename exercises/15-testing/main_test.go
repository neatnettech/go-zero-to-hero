package main

import (
	"fmt"
	"testing"
)

// === BASIC TESTS ===

// Test functions MUST:
// - Be in a _test.go file
// - Start with "Test" followed by an uppercase letter
// - Take *testing.T as the only parameter

func TestAdd(t *testing.T) {
	got := Add(2, 3)
	want := 5
	if got != want {
		t.Errorf("Add(2, 3) = %d; want %d", got, want)
	}
}

// === TABLE-DRIVEN TESTS ===
// This is THE standard Go testing pattern. Interviewers love it.

func TestAddTableDriven(t *testing.T) {
	tests := []struct {
		name string
		a, b int
		want int
	}{
		{"positive numbers", 2, 3, 5},
		{"zeros", 0, 0, 0},
		{"negative numbers", -1, -2, -3},
		{"mixed signs", -1, 5, 4},
		{"large numbers", 1000000, 2000000, 3000000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Add(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("Add(%d, %d) = %d; want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestIsEven(t *testing.T) {
	tests := []struct {
		input int
		want  bool
	}{
		{0, true},
		{1, false},
		{2, true},
		{-2, true},
		{-3, false},
		{100, true},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("IsEven(%d)", tt.input), func(t *testing.T) {
			got := IsEven(tt.input)
			if got != tt.want {
				t.Errorf("IsEven(%d) = %v; want %v", tt.input, got, tt.want)
			}
		})
	}
}

func TestReverse(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"hello", "olleh"},
		{"", ""},
		{"a", "a"},
		{"racecar", "racecar"},
		{"Go is fun", "nuf si oG"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := Reverse(tt.input)
			if got != tt.want {
				t.Errorf("Reverse(%q) = %q; want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestFibonacci(t *testing.T) {
	tests := []struct {
		n    int
		want int
	}{
		{0, 0},
		{1, 1},
		{2, 1},
		{3, 2},
		{4, 3},
		{5, 5},
		{10, 55},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("Fib(%d)", tt.n), func(t *testing.T) {
			got := Fibonacci(tt.n)
			if got != tt.want {
				t.Errorf("Fibonacci(%d) = %d; want %d", tt.n, got, tt.want)
			}
		})
	}
}

// === BENCHMARKS ===
// Run: go test -bench=. -benchmem

func BenchmarkFibonacci(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Fibonacci(20)
	}
}
