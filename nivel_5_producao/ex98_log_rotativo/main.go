package main

// Exercicio: Exercício 98 — Log rotativo
//
// Objetivo: Grave cada mensagem no arquivo correspondente à data, alternando o arquivo diariamente.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import (
	_ "fmt"
	_ "os"
	_ "path/filepath"
	"time"
)

func GravarLogPorData(diretorio string, data time.Time, mensagem string) (string, error) {
	panic("TODO: implemente GravarLogPorData")
}

func main() {}
