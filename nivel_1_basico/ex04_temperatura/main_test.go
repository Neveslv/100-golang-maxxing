package main

import "testing"

func TestCelsiusParaFahrenheit(t *testing.T) {
	casos := []struct {
		celsius, want float64
	}{
		{0, 32},
		{100, 212},
		{-40, -40},
	}
	for _, tt := range casos {
		if got := CelsiusParaFahrenheit(tt.celsius); got != tt.want {
			t.Errorf("CelsiusParaFahrenheit(%v) = %v, want %v", tt.celsius, got, tt.want)
		}
	}
}
