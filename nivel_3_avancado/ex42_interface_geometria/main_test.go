package main

import (
	"math"
	"testing"
)

func TestFormas(t *testing.T) {
	var formas []Forma = []Forma{Quadrado{Lado: 3}, Circulo{Raio: 2}}
	if got := formas[0].Area(); got != 9 {
		t.Errorf("área do quadrado = %v, want 9", got)
	}
	if got := formas[1].Area(); math.Abs(got-4*math.Pi) > 1e-9 {
		t.Errorf("área do círculo = %v, want %v", got, 4*math.Pi)
	}
}
