package main

import (
	"reflect"
	"testing"
)

func TestWorkerPool(t *testing.T) {
	got := WorkerPool([]int{1, 2, 3, 4, 5}, 3)
	if want := []int{2, 4, 6, 8, 10}; !reflect.DeepEqual(got, want) {
		t.Fatalf("WorkerPool() = %v, want %v", got, want)
	}
}
