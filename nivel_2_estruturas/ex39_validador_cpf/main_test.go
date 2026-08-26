package main

import "testing"

func TestValidarCPF(t *testing.T) {
	casos := map[string]bool{"12345678901": true, "123.456.789-01": false, "123": false, "1234567890a": false}
	for entrada, want := range casos {
		if got := ValidarCPF(entrada); got != want {
			t.Errorf("ValidarCPF(%q) = %v, want %v", entrada, got, want)
		}
	}
}
