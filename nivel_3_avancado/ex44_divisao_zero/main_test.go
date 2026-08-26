package main

import (
	"errors"
	"testing"
)

func TestDividir(t *testing.T) {
	if got, err := Dividir(8, 2); err != nil || got != 4 {
		t.Fatalf("Dividir(8, 2) = %v, %v; want 4, nil", got, err)
	}
	_, err := Dividir(1, 0)
	var alvo ErroDivisaoZero
	if !errors.As(err, &alvo) {
		t.Fatalf("erro = %v, want ErroDivisaoZero", err)
	}
}
