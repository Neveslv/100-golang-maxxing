package main

import "testing"

func TestSomaEmDuasGoroutines(t *testing.T) {
	if got := SomaEmDuasGoroutines([]int{1, 2, 3, 4, 5}); got != 15 {
		t.Fatalf("soma = %d, want 15", got)
	}
	if got := SomaEmDuasGoroutines(nil); got != 0 {
		t.Fatalf("soma vazia = %d, want 0", got)
	}
}
