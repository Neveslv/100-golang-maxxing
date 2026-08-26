package main

import "testing"

func TestSomaDiagonal(t *testing.T) {
	matriz := [3][3]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	if got := SomaDiagonal(matriz); got != 15 {
		t.Fatalf("SomaDiagonal() = %d, want 15", got)
	}
}
