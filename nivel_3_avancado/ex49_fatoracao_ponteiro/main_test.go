package main

import "testing"

func TestFatorialNoPonteiro(t *testing.T) {
	valor := 5
	FatorialNoPonteiro(&valor)
	if valor != 120 {
		t.Fatalf("valor = %d, want 120", valor)
	}
}
