package main

import "testing"

func TestSomaAteN(t *testing.T) {
	casos := map[int]int{1: 1, 5: 15, 0: 0, -2: 0}
	for entrada, want := range casos {
		if got := SomaAteN(entrada); got != want {
			t.Errorf("SomaAteN(%d) = %d, want %d", entrada, got, want)
		}
	}
}
