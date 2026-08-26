package main

import "testing"

func TestSubstituirSubstring(t *testing.T) {
	got := SubstituirSubstring("go é legal; go é simples", "go", "Go")
	if got != "Go é legal; Go é simples" {
		t.Fatalf("SubstituirSubstring() = %q", got)
	}
}
