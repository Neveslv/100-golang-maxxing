package main

import "fmt"

// Exercício: Exercício 06 — Fatorial
//
// Objetivo: Calcule o fatorial com um loop for na função Fatorial; para números negativos retorne zero.
//
// A implementação de referência está em resposta.go e os testes mostram o
// comportamento esperado. Escreva sua própria resposta neste arquivo ou use
// este main como ponto de partida para experimentar a solução.

func Fatorial(n int) int {
	if n < 0 {
		return 0
	}

	fac := 1

	for num := 2; num <= n; num++ {
		fac *= num
	}
	return fac
}

func main() {
	fmt.Println(Fatorial(5))
}
