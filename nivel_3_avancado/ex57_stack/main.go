package main

// Exercicio: Exercício 57 — Stack
//
// Objetivo: Crie uma pilha com Push e Pop; Pop em pilha vazia deve retornar erro.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import _ "errors"

type Stack struct{ valores []int }

func NovaStack() *Stack {
	panic("TODO: implemente NovaStack")
}
func (s *Stack) Push(valor int) {
	panic("TODO: implemente Push")
}
func (s *Stack) Pop() (int, error) {
	panic("TODO: implemente Pop")
}
func (s *Stack) Len() int {
	panic("TODO: implemente Len")
}

func main() {}
