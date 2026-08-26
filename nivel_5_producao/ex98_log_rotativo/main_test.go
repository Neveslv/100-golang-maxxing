package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestGravarLogPorData(t *testing.T) {
	diretorio := t.TempDir()
	primeiro, err := GravarLogPorData(diretorio, time.Date(2026, 8, 26, 10, 0, 0, 0, time.UTC), "início")
	if err != nil {
		t.Fatal(err)
	}
	segundo, err := GravarLogPorData(diretorio, time.Date(2026, 8, 27, 10, 0, 0, 0, time.UTC), "continuação")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(primeiro) == filepath.Base(segundo) {
		t.Fatal("datas diferentes deveriam usar arquivos diferentes")
	}
	conteudo, _ := os.ReadFile(primeiro)
	if !strings.Contains(string(conteudo), "início") {
		t.Fatalf("conteúdo = %q", conteudo)
	}
}
