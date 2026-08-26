package main

import "testing"

func TestMemoriaDB(t *testing.T) {
	var banco DB = NovaMemoriaDB()
	if err := banco.Salvar("nome", "Ana"); err != nil {
		t.Fatal(err)
	}
	if got, err := banco.Buscar("nome"); err != nil || got != "Ana" {
		t.Fatalf("Buscar(nome) = %q, %v; want Ana, nil", got, err)
	}
	if _, err := banco.Buscar("ausente"); err == nil {
		t.Fatal("chave ausente deveria retornar erro")
	}
}
