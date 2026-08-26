package main

import "testing"

func TestEhPalindromo(t *testing.T) {
	casos := map[string]bool{"radar": true, "A base do teto desaba": true, "golang": false, "": true}
	for entrada, want := range casos {
		if got := EhPalindromo(entrada); got != want {
			t.Errorf("EhPalindromo(%q) = %v, want %v", entrada, got, want)
		}
	}
}
