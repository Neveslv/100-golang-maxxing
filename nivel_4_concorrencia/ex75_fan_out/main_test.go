package main

import (
	"reflect"
	"testing"
)

func TestFanOut(t *testing.T) {
	got := FanOut([]int{1, 2, 3, 4}, 2)
	if want := []int{2, 4, 6, 8}; !reflect.DeepEqual(got, want) {
		t.Fatalf("FanOut() = %v, want %v", got, want)
	}
}
