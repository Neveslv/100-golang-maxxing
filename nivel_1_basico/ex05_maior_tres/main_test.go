package main

import "testing"

func TestMaiorDeTres(t *testing.T) {
	casos := []struct {
		a, b, c, want int
	}{
		{1, 9, 3, 9},
		{-5, -2, -8, -2},
		{4, 4, 1, 4},
	}
	for _, tt := range casos {
		if got := MaiorDeTres(tt.a, tt.b, tt.c); got != tt.want {
			t.Errorf("MaiorDeTres(%d, %d, %d) = %d, want %d", tt.a, tt.b, tt.c, got, tt.want)
		}
	}
}
