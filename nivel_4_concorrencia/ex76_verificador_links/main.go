package main

// Exercicio: Exercício 76 — Verificador de links
//
// Objetivo: Consulte status HTTP de vários links concorrentemente e retorne 0 para falhas de rede.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import (
	_ "io"
	"net/http"
	_ "sync"
)

func VerificarLinks(urls []string, client *http.Client) map[string]int {
	panic("TODO: implemente VerificarLinks")
}

func main() {}
