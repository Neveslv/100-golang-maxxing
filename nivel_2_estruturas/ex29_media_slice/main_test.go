package main

import "testing"

func TestMedia(t *testing.T) {
	if got := Media([]float64{5, 7, 9}); got != 7 {
		t.Fatalf("Media() = %v, want 7", got)
	}
	if got := Media(nil); got != 0 {
		t.Fatalf("Media(nil) = %v, want 0", got)
	}
}
