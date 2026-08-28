package main

import "fmt"

// Exercício: Exercício 01 — Olá, Mundo
//
// Objetivo: Crie uma função OlaMundo() que retorne exatamente a string Olá, Mundo.
//
// A implementação de referência está em resposta.go e os testes mostram o
// comportamento esperado. Escreva sua própria resposta neste arquivo ou use
// este main como ponto de partida para experimentar a solução.

func OlaMundo() string {
	return "Olá, Mundo"
}

func main() {
	fmt.Println(OlaMundo())
}
