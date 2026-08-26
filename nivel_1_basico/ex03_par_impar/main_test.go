package main

import "testing"

func TestEhPar(t *testing.T) {
	for numero, want := range map[int]bool{0: true, 2: true, 7: false, -4: true} {
		if got := EhPar(numero); got != want {
			t.Errorf("EhPar(%d) = %v, want %v", numero, got, want)
		}
	}
}
