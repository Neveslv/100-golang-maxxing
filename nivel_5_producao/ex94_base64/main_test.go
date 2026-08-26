package main

import "testing"

func TestBase64(t *testing.T) {
	codificado := CodificarBase64("Go")
	if codificado != "R28=" {
		t.Fatalf("codificado = %q", codificado)
	}
	if got, err := DecodificarBase64(codificado); err != nil || got != "Go" {
		t.Fatalf("decodificado = %q, %v", got, err)
	}
	if _, err := DecodificarBase64("!"); err == nil {
		t.Fatal("base64 inválido deveria falhar")
	}
}
