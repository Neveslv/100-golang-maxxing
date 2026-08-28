package main

import (
	"fmt"
)

// Exercício: Exercício 05 — Maior de três
//
// Objetivo: Retorne o maior entre três inteiros usando a função MaiorDeTres.
//
// A implementação de referência está em resposta.go e os testes mostram o
// comportamento esperado. Escreva sua própria resposta neste arquivo ou use
// este main como ponto de partida para experimentar a solução.

func MaiorDeTres(a, b, c int) int {
	if a > b && a > c {
		return a
	} else if b > c && b > a {
		return b
	} else {
		return c
	}
}

func main() {
	fmt.Println(MaiorDeTres(14, 22, 13))
}
