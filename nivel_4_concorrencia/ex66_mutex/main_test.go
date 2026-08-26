package main

import "testing"

func TestIncrementarComMutex(t *testing.T) {
	if got := IncrementarComMutex(100, 4); got != 400 {
		t.Fatalf("total = %d, want 400", got)
	}
}
