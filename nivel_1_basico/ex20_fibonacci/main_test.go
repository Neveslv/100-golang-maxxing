package main

import "testing"

func TestFibonacci(t *testing.T) {
	casos := map[int]int{0: 0, 1: 1, 2: 1, 7: 13, -1: 0}
	for entrada, want := range casos {
		if got := Fibonacci(entrada); got != want {
			t.Errorf("Fibonacci(%d) = %d, want %d", entrada, got, want)
		}
	}
}
