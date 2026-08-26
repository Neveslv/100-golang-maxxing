package main

import "testing"

func TestExisteChave(t *testing.T) {
	mapa := map[string]string{"nome": "Ana"}
	if !ExisteChave(mapa, "nome") {
		t.Fatal("chave existente deveria ser encontrada")
	}
	if ExisteChave(mapa, "idade") {
		t.Fatal("chave ausente não deveria ser encontrada")
	}
}
