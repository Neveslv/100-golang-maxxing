package main

import "fmt"

// Exercício: Exercício 02 — Soma
//
// Objetivo: Receba dois inteiros e retorne a soma deles na função Soma.
//
// A implementação de referência está em resposta.go e os testes mostram o
// comportamento esperado. Escreva sua própria resposta neste arquivo ou use
// este main como ponto de partida para experimentar a solução.
func Soma(a, b int) int {
	return a + b
}

func main() {
	fmt.Println(Soma(2, 3))
}
