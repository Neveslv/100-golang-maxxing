package main

import "testing"

func TestContarPalavras(t *testing.T) {
	casos := map[string]int{"Go é simples": 3, "  uma   frase ": 2, "": 0}
	for entrada, want := range casos {
		if got := ContarPalavras(entrada); got != want {
			t.Errorf("ContarPalavras(%q) = %d, want %d", entrada, got, want)
		}
	}
}
