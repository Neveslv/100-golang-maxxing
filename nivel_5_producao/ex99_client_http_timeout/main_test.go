package main

import (
	"testing"
	"time"
)

func TestNovoClienteHTTP(t *testing.T) {
	if got := NovoClienteHTTP().Timeout; got != 500*time.Millisecond {
		t.Fatalf("timeout = %v, want 500ms", got)
	}
}
