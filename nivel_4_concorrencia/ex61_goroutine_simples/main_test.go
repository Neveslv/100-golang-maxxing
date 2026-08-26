package main

import "testing"

func TestIncrementarConcorrente(t *testing.T) {
	if got := IncrementarConcorrente(1000); got != 1000 {
		t.Fatalf("IncrementarConcorrente(1000) = %d, want 1000", got)
	}
}
