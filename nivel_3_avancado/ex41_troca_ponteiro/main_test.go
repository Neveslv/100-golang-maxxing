package main

import "testing"

func TestTrocar(t *testing.T) {
	a, b := 10, 20
	Trocar(&a, &b)
	if a != 20 || b != 10 {
		t.Fatalf("depois da troca = %d, %d; want 20, 10", a, b)
	}
}
