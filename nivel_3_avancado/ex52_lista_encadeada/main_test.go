package main

import (
	"reflect"
	"testing"
)

func TestLista(t *testing.T) {
	var lista Lista
	lista.Adicionar(1)
	lista.Adicionar(2)
	lista.Adicionar(3)
	if got := lista.Valores(); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("Valores() = %v", got)
	}
	if lista.Inicio == nil || lista.Inicio.Proximo == nil {
		t.Fatal("os nós deveriam apontar para o próximo elemento")
	}
}
