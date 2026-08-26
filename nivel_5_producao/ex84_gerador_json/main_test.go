package main

import "testing"

func TestUsuarioParaJSON(t *testing.T) {
	got, err := UsuarioParaJSON(Usuario{Nome: "Bia", Email: "bia@exemplo.com"})
	if err != nil {
		t.Fatal(err)
	}
	if got != `{"nome":"Bia","email":"bia@exemplo.com"}` {
		t.Fatalf("JSON = %q", got)
	}
}
