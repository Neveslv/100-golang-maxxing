package main

import (
	"reflect"
	"testing"
)

func TestProcessarFila(t *testing.T) {
	got := ProcessarFila([]int{1, 2, 3})
	if want := []int{2, 4, 6}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ProcessarFila() = %v, want %v", got, want)
	}
}
