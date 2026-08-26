package main

import (
	"reflect"
	"testing"
)

func TestRemoverDuplicados(t *testing.T) {
	got := RemoverDuplicados([]int{3, 1, 3, 2, 1, 2})
	want := []int{3, 1, 2}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("RemoverDuplicados() = %v, want %v", got, want)
	}
}
