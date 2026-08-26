package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEscreverTarefas(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "tarefas.txt")
	if err := EscreverTarefas(caminho, []string{"estudar Go", "escrever testes"}); err != nil {
		t.Fatal(err)
	}
	conteudo, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	if string(conteudo) != "estudar Go\nescrever testes" {
		t.Fatalf("conteúdo = %q", conteudo)
	}
}
