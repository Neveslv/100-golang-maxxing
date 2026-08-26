package main

import "testing"

func TestBuscaLinear(t *testing.T) {
	valores := []int{4, 8, 15}
	if got := BuscaLinear(valores, 8); got != 1 {
		t.Fatalf("BuscaLinear() = %d, want 1", got)
	}
	if got := BuscaLinear(valores, 9); got != -1 {
		t.Fatalf("BuscaLinear() = %d, want -1", got)
	}
}
