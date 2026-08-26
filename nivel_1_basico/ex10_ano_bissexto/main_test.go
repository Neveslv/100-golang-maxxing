package main

import "testing"

func TestEhBissexto(t *testing.T) {
	casos := map[int]bool{2024: true, 1900: false, 2000: true, 2023: false}
	for ano, want := range casos {
		if got := EhBissexto(ano); got != want {
			t.Errorf("EhBissexto(%d) = %v, want %v", ano, got, want)
		}
	}
}
