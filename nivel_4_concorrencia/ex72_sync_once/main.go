package main

// Exercicio: Exercício 72 — sync.Once
//
// Objetivo: Garanta que uma inicialização aconteça uma única vez mesmo com chamadas concorrentes.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import "sync"

type Inicializador struct {
	once              sync.Once
	ValorInicializado int
}

func (i *Inicializador) Inicializar(fn func() int) {
	panic("TODO: implemente Inicializar")
}

func main() {}
