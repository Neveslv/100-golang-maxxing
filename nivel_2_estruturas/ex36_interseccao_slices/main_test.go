package main

import (
	"reflect"
	"testing"
)

func TestInterseccao(t *testing.T) {
	got := Interseccao([]int{1, 2, 2, 4}, []int{2, 3, 4})
	want := []int{2, 4}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Interseccao() = %v, want %v", got, want)
	}
}
