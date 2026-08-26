package main

import "testing"

func TestMetrosParaCentimetros(t *testing.T) {
	casos := map[float64]float64{1: 100, 2.5: 250, 0: 0}
	for entrada, want := range casos {
		if got := MetrosParaCentimetros(entrada); got != want {
			t.Errorf("MetrosParaCentimetros(%v) = %v, want %v", entrada, got, want)
		}
	}
}
