package main

import "testing"

func TestIncrementarComRegistro(t *testing.T) {
	contador := 4
	var registro []int
	IncrementarComRegistro(&contador, &registro)
	if contador != 5 {
		t.Fatalf("contador = %d, want 5", contador)
	}
	if len(registro) != 1 || registro[0] != 5 {
		t.Fatalf("registro = %v, want [5]", registro)
	}
}
