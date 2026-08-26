package main

import "testing"

func TestRetangulo(t *testing.T) {
	retangulo := Retangulo{Largura: 4, Altura: 3}
	if got := retangulo.Area(); got != 12 {
		t.Errorf("Area() = %v, want 12", got)
	}
	if got := retangulo.Perimetro(); got != 14 {
		t.Errorf("Perimetro() = %v, want 14", got)
	}
}
