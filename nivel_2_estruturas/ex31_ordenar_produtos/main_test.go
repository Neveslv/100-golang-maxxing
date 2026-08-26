package main

import (
	"reflect"
	"testing"
)

func TestOrdenarProdutos(t *testing.T) {
	entrada := []Produto{{"C", 30}, {"A", 10}, {"B", 20}}
	got := OrdenarProdutos(entrada)
	want := []Produto{{"A", 10}, {"B", 20}, {"C", 30}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("OrdenarProdutos() = %v, want %v", got, want)
	}
	if entrada[0].Nome != "C" {
		t.Fatal("o slice original não deveria ser alterado")
	}
}
