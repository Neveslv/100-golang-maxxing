package main

import "testing"

func TestGeradorID(t *testing.T) {
	gerar := GeradorID(10)
	if got := gerar(); got != 11 {
		t.Fatalf("primeiro ID = %d, want 11", got)
	}
	if got := gerar(); got != 12 {
		t.Fatalf("segundo ID = %d, want 12", got)
	}
	outro := GeradorID(0)
	if got := outro(); got != 1 {
		t.Fatalf("closures deveriam manter estados separados; got %d", got)
	}
}
