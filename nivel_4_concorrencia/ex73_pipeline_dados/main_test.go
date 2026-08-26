package main

import (
	"reflect"
	"testing"
)

func TestPipeline(t *testing.T) {
	got := Pipeline([]int{1, 2, 3})
	if want := []int{2, 4, 6}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Pipeline() = %v, want %v", got, want)
	}
}
