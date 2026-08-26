package main

import (
	"sort"
	"testing"
)

func TestMultiplexar(t *testing.T) {
	primeiro := make(chan string, 2)
	segundo := make(chan string, 2)
	primeiro <- "a"
	primeiro <- "b"
	segundo <- "c"
	segundo <- "d"
	close(primeiro)
	close(segundo)
	got := Multiplexar(primeiro, segundo)
	sort.Strings(got)
	want := []string{"a", "b", "c", "d"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Multiplexar() = %v, want %v", got, want)
		}
	}
}
