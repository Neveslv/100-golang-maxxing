package main

// Exercicio: Exercício 85 — Servidor HTTP
//
// Objetivo: Crie um handler e um servidor com a rota /ping respondendo pong.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import (
	_ "fmt"
	"net/http"
)

func PingHandler(w http.ResponseWriter, r *http.Request) {
	panic("TODO: implemente PingHandler")
}
func NovoServidorPing() http.Handler {
	panic("TODO: implemente NovoServidorPing")
}

func main() {}
