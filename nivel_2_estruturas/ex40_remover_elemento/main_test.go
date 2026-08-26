package main

import (
	"reflect"
	"testing"
)

func TestRemoverElemento(t *testing.T) {
	entrada := []int{10, 20, 30}
	if got := RemoverElemento(entrada, 1); !reflect.DeepEqual(got, []int{10, 30}) {
		t.Fatalf("remoção = %v", got)
	}
	if !reflect.DeepEqual(entrada, []int{10, 20, 30}) {
		t.Fatal("a entrada não deveria ser alterada")
	}
}
