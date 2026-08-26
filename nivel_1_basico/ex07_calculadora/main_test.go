package main

import "testing"

func TestCalculadora(t *testing.T) {
	casos := []struct {
		a, b     float64
		operador rune
		want     float64
	}{
		{8, 2, '+', 10},
		{8, 2, '-', 6},
		{8, 2, '*', 16},
		{8, 2, '/', 4},
	}
	for _, tt := range casos {
		got, err := Calculadora(tt.a, tt.b, tt.operador)
		if err != nil || got != tt.want {
			t.Errorf("Calculadora(%v, %v, %q) = %v, %v; want %v, nil", tt.a, tt.b, tt.operador, got, err, tt.want)
		}
	}
	if _, err := Calculadora(1, 0, '/'); err == nil {
		t.Fatal("divisão por zero deveria retornar erro")
	}
	if _, err := Calculadora(1, 1, '%'); err == nil {
		t.Fatal("operador inválido deveria retornar erro")
	}
}
