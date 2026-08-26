package main

import "testing"

func TestEhPrimo(t *testing.T) {
	casos := map[int]bool{1: false, 2: true, 17: true, 18: false, -3: false}
	for entrada, want := range casos {
		if got := EhPrimo(entrada); got != want {
			t.Errorf("EhPrimo(%d) = %v, want %v", entrada, got, want)
		}
	}
}
