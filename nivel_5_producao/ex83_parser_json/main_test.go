package main

import "testing"

func TestParseUsuarioJSON(t *testing.T) {
	usuario, err := ParseUsuarioJSON(`{"nome":"Ana","email":"ana@exemplo.com"}`)
	if err != nil || usuario.Nome != "Ana" || usuario.Email != "ana@exemplo.com" {
		t.Fatalf("usuario = %#v, err=%v", usuario, err)
	}
	if _, err := ParseUsuarioJSON("{"); err == nil {
		t.Fatal("JSON inválido deveria retornar erro")
	}
}
