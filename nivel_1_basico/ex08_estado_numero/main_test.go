package main

import "testing"

func TestEstadoNumero(t *testing.T) {
	casos := map[int]string{10: "Positivo", -2: "Negativo", 0: "Zero"}
	for entrada, want := range casos {
		if got := EstadoNumero(entrada); got != want {
			t.Errorf("EstadoNumero(%d) = %q, want %q", entrada, got, want)
		}
	}
}
