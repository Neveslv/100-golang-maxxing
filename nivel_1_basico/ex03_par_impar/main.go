package main

import (
	"fmt"
)

// Exercício: Exercício 03 — Par ou ímpar
//
// Objetivo: Implemente EhPar para informar se um inteiro é par.
//
// A implementação de referência está em resposta.go e os testes mostram o
// comportamento esperado. Escreva sua própria resposta neste arquivo ou use
// este main como ponto de partida para experimentar a solução.

func EhPar(numero int) bool {
	if numero%2 == 0 {
		return true
	}
	return false
}

func main() {
	fmt.Println(EhPar(2))
}
