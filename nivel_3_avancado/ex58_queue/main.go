package main

// Exercicio: Exercício 58 — Queue
//
// Objetivo: Crie uma fila com Enqueue e Dequeue em ordem FIFO.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import _ "errors"

type Queue struct{ valores []int }

func NovaQueue() *Queue {
	panic("TODO: implemente NovaQueue")
}
func (q *Queue) Enqueue(valor int) {
	panic("TODO: implemente Enqueue")
}
func (q *Queue) Dequeue() (int, error) {
	panic("TODO: implemente Dequeue")
}
func (q *Queue) Len() int {
	panic("TODO: implemente Len")
}

func main() {}
