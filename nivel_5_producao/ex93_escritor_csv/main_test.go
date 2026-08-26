package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEscreverCSV(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "relatorio.csv")
	if err := EscreverCSV(caminho, []Relatorio{{Nome: "Ana", Valor: 10.5}}); err != nil {
		t.Fatal(err)
	}
	conteudo, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	if string(conteudo) != "nome,valor\nAna,10.5\n" {
		t.Fatalf("CSV = %q", conteudo)
	}
}
