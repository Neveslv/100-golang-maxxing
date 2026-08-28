package main

// Exercicio: Exercício 52 — Lista encadeada
//
// Objetivo: Modele nós ligados por *Node e permita adicionar valores e percorrer a lista.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
type Node struct {
	Valor   int
	Proximo *Node
}
type Lista struct{ Inicio *Node }

func (l *Lista) Adicionar(valor int) {
	panic("TODO: implemente Adicionar")
}
func (l *Lista) Valores() []int {
	panic("TODO: implemente Valores")
}

func main() {}
