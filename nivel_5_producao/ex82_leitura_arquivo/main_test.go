package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestContarLinhas(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "entrada.txt")
	if err := os.WriteFile(caminho, []byte("a\nb\nc"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := ContarLinhas(caminho); err != nil || got != 3 {
		t.Fatalf("ContarLinhas() = %d, %v; want 3, nil", got, err)
	}
}
