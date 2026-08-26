package main

import "testing"

func TestSenha(t *testing.T) {
	hash := HashSenha("segredo")
	if hash == "segredo" || !ValidarSenha("segredo", hash) {
		t.Fatal("a senha correta deveria validar contra o hash")
	}
	if ValidarSenha("errada", hash) {
		t.Fatal("senha errada não deveria validar")
	}
}
