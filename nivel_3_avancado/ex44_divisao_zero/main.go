package main

// Exercicio: Exercício 44 — Divisão por zero
//
// Objetivo: Retorne um erro customizado quando o denominador for zero.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import "errors"

type ErroDivisaoZero struct{}

func (ErroDivisaoZero) Error() string {
	panic("TODO: implemente Error")
}
func Dividir(a, b float64) (float64, error) {
	panic("TODO: implemente Dividir")
}

var _ error = ErroDivisaoZero{}
var _ = errors.Is

func main() {}
