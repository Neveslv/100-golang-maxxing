package main

import "testing"

func TestContarVogais(t *testing.T) {
	casos := map[string]int{"Olá, Mundo!": 4, "xyz": 0, "AEIOU": 5}
	for entrada, want := range casos {
		if got := ContarVogais(entrada); got != want {
			t.Errorf("ContarVogais(%q) = %d, want %d", entrada, got, want)
		}
	}
}
