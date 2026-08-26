package main

import "testing"

func TestRateLimiter(t *testing.T) {
	limitador := NovoRateLimiter(2)
	if !limitador.Permitir() || !limitador.Permitir() {
		t.Fatal("as duas primeiras requisições deveriam ser permitidas")
	}
	if limitador.Permitir() {
		t.Fatal("a terceira requisição deveria ser limitada")
	}
}
