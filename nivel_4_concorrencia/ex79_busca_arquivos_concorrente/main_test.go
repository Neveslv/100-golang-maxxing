package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBuscarTermoArquivos(t *testing.T) {
	diretorio := t.TempDir()
	um := filepath.Join(diretorio, "um.txt")
	dois := filepath.Join(diretorio, "dois.txt")
	if err := os.WriteFile(um, []byte("tem Go aqui"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dois, []byte("não tem a palavra"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := BuscarTermoArquivos([]string{dois, um}, "Go")
	if want := []string{um}; !reflect.DeepEqual(got, want) {
		t.Fatalf("BuscarTermoArquivos() = %v, want %v", got, want)
	}
}
