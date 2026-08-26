package main

import "testing"

func TestLerEnv(t *testing.T) {
	t.Setenv("DESAFIO_GO", "ativo")
	if got := LerEnv("DESAFIO_GO", "inativo"); got != "ativo" {
		t.Fatalf("valor = %q", got)
	}
	if got := LerEnv("DESAFIO_GO_AUSENTE", "padrão"); got != "padrão" {
		t.Fatalf("padrão = %q", got)
	}
}
