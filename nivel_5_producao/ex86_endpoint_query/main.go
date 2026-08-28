package main

// Exercicio: Exercício 86 — Endpoint com query string
//
// Objetivo: Crie /saudacao lendo ?nome= e respondendo uma saudação personalizada.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import (
	_ "fmt"
	"net/http"
	_ "strings"
)

func SaudacaoHandler(w http.ResponseWriter, r *http.Request) {
	panic("TODO: implemente SaudacaoHandler")
}
func NovoServidorSaudacao() http.Handler {
	panic("TODO: implemente NovoServidorSaudacao")
}

func main() {}
