package main

import "testing"

func TestSoma(t *testing.T) {
	testes := []struct {
		a, b, want int
	}{
		{2, 3, 5},
		{-4, 7, 3},
	}
	for _, tt := range testes {
		if got := Soma(tt.a, tt.b); got != tt.want {
			t.Errorf("Soma(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}
