package main

import "testing"

func TestFatorial(t *testing.T) {
	casos := map[int]int{0: 1, 1: 1, 5: 120, -1: 0}
	for entrada, want := range casos {
		if got := Fatorial(entrada); got != want {
			t.Errorf("Fatorial(%d) = %d, want %d", entrada, got, want)
		}
	}
}
