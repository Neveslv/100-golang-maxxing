package main

import (
	"reflect"
	"testing"
)

func TestFiltrarPares(t *testing.T) {
	got := FiltrarPares([]int{1, 2, 3, 4, 6})
	if want := []int{2, 4, 6}; !reflect.DeepEqual(got, want) {
		t.Fatalf("FiltrarPares() = %v, want %v", got, want)
	}
}
