package main

// Exercicio: Exercício 91 — Validador de token
//
// Objetivo: Valide o token esperado no cabeçalho Authorization usando o esquema Bearer.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import "net/http"

func ValidarToken(r *http.Request, esperado string) bool {
	panic("TODO: implemente ValidarToken")
}
func MiddlewareToken(proximo http.Handler, esperado string) http.Handler {
	panic("TODO: implemente MiddlewareToken")
}

func main() {}
