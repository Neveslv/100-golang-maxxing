package main

import (
	"sort"
	"testing"
)

func TestFanIn(t *testing.T) {
	a := make(chan int, 2)
	b := make(chan int, 2)
	a <- 1
	a <- 2
	b <- 3
	b <- 4
	close(a)
	close(b)
	var got []int
	for valor := range FanIn(a, b) {
		got = append(got, valor)
	}
	sort.Ints(got)
	want := []int{1, 2, 3, 4}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("FanIn() = %v, want %v", got, want)
		}
	}
}
