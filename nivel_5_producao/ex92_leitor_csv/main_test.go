package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLerCSV(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "pessoas.csv")
	conteudo := "nome,idade\nAna,20\nBia,30\n"
	if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
	registros, err := LerCSV(caminho)
	if err != nil || len(registros) != 2 || registros[1].Nome != "Bia" || registros[1].Idade != 30 {
		t.Fatalf("registros = %#v, err=%v", registros, err)
	}
}
