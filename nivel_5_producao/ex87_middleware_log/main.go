package main

// Exercicio: Exercício 87 — Middleware de log
//
// Objetivo: Registre método, caminho e tempo de execução ao redor de um handler HTTP.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import (
	_ "fmt"
	"net/http"
	_ "time"
)

func MiddlewareLog(proximo http.Handler, registrar func(string)) http.Handler {
	panic("TODO: implemente MiddlewareLog")
}

func main() {}
