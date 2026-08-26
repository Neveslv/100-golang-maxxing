package main

import "testing"

func TestParseInteiro(t *testing.T) {
	if got, err := ParseInteiro("42"); err != nil || got != 42 {
		t.Fatalf("ParseInteiro(42) = %d, %v", got, err)
	}
	if _, err := ParseInteiro("abc"); err == nil {
		t.Fatal("texto inválido deveria retornar erro")
	}
}
