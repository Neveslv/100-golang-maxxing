package main

import (
	"fmt"
)

// Exercício: Exercício 04 — Temperatura
//
// Objetivo: Converta Celsius para Fahrenheit usando Fahrenheit = Celsius*9/5 + 32.
//
// A implementação de referência está em resposta.go e os testes mostram o
// comportamento esperado. Escreva sua própria resposta neste arquivo ou use
// este main como ponto de partida para experimentar a solução.

func CelsiusParaFahrenheit(celsius float64) float64 {
	return celsius*9/5 + 32
}

func main() {
	fmt.Println(CelsiusParaFahrenheit(32))
}
