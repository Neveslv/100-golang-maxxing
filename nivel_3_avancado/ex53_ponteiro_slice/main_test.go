package main

import (
	"reflect"
	"testing"
)

func TestRedimensionarSlice(t *testing.T) {
	valores := []int{1, 2, 3}
	RedimensionarSlice(&valores, 5)
	if !reflect.DeepEqual(valores, []int{1, 2, 3, 0, 0}) {
		t.Fatalf("aumentado = %v", valores)
	}
	RedimensionarSlice(&valores, 2)
	if !reflect.DeepEqual(valores, []int{1, 2}) {
		t.Fatalf("reduzido = %v", valores)
	}
}
