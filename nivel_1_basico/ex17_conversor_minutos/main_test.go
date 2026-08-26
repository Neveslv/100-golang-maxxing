package main

import "testing"

func TestConverterMinutos(t *testing.T) {
	casos := map[int]string{0: "0h 0m", 90: "1h 30m", 125: "2h 5m", -1: "0h 0m"}
	for entrada, want := range casos {
		if got := ConverterMinutos(entrada); got != want {
			t.Errorf("ConverterMinutos(%d) = %q, want %q", entrada, got, want)
		}
	}
}
