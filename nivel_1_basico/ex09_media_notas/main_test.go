package main

import "testing"

func TestAprovado(t *testing.T) {
	casos := []struct {
		notas [3]float64
		want  bool
	}{
		{[3]float64{6, 6, 6}, true},
		{[3]float64{5, 6, 5}, false},
	}
	for _, tt := range casos {
		if got := Aprovado(tt.notas[0], tt.notas[1], tt.notas[2]); got != tt.want {
			t.Errorf("Aprovado(%v) = %v, want %v", tt.notas, got, tt.want)
		}
	}
}
