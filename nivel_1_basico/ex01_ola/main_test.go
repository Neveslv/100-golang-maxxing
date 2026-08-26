package main

import "testing"

func TestOlaMundo(t *testing.T) {
	if got := OlaMundo(); got != "Olá, Mundo" {
		t.Fatalf("OlaMundo() = %q, want %q", got, "Olá, Mundo")
	}
}
