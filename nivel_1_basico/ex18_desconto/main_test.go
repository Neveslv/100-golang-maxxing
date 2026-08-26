package main

import "testing"

func TestAplicarDesconto(t *testing.T) {
	if got := AplicarDesconto(100, 10); got != 90 {
		t.Fatalf("AplicarDesconto(100, 10) = %v, want 90", got)
	}
	if got := AplicarDesconto(80, 25); got != 60 {
		t.Fatalf("AplicarDesconto(80, 25) = %v, want 60", got)
	}
}
