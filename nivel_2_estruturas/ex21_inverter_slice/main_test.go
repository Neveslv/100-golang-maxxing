package main

import (
	"reflect"
	"testing"
)

func TestInverterSlice(t *testing.T) {
	entrada := []int{1, 2, 3, 4}
	want := []int{4, 3, 2, 1}
	if got := InverterSlice(entrada); !reflect.DeepEqual(got, want) {
		t.Fatalf("InverterSlice(%v) = %v, want %v", entrada, got, want)
	}
	if !reflect.DeepEqual(entrada, []int{1, 2, 3, 4}) {
		t.Fatal("a entrada não deveria ser alterada")
	}
}
