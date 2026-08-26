package main

import (
	"reflect"
	"testing"
)

func TestAlternarSlices(t *testing.T) {
	got := AlternarSlices([]string{"a", "c"}, []string{"b", "d", "e"})
	want := []string{"a", "b", "c", "d", "e"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("AlternarSlices() = %v, want %v", got, want)
	}
}
