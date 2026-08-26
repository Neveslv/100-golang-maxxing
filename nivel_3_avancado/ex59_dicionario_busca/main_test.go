package main

import "testing"

func TestDicionario(t *testing.T) {
	dicionario := NovoDicionario(map[string]string{"go": "linguagem"})
	if got, err := dicionario.Buscar("go"); err != nil || got != "linguagem" {
		t.Fatalf("Buscar(go) = %q, %v", got, err)
	}
	if _, err := dicionario.Buscar("rust"); err == nil {
		t.Fatal("palavra ausente deveria retornar erro")
	}
}
