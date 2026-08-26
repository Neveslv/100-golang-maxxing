package main

import "testing"

func TestInverterString(t *testing.T) {
	casos := map[string]string{"Go": "oG", "Olá": "álO", "": ""}
	for entrada, want := range casos {
		if got := InverterString(entrada); got != want {
			t.Errorf("InverterString(%q) = %q, want %q", entrada, got, want)
		}
	}
}
