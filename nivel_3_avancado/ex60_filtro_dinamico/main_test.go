package main

import (
	"reflect"
	"testing"
)

func TestFiltrarDinamico(t *testing.T) {
	got := FiltrarDinamico([]int{1, 2, 3, 4}, func(valor int) bool { return valor > 2 })
	if want := []int{3, 4}; !reflect.DeepEqual(got, want) {
		t.Fatalf("FiltrarDinamico() = %v, want %v", got, want)
	}
}
