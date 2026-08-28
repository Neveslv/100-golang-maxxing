package main

// Exercicio: Exercício 67 — Contador atômico
//
// Objetivo: Implemente um contador usando operações de sync/atomic.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import _ "sync/atomic"

type ContadorAtomico struct{ valor int64 }

func (c *ContadorAtomico) Incrementar() {
	panic("TODO: implemente Incrementar")
}
func (c *ContadorAtomico) Valor() int64 {
	panic("TODO: implemente Valor")
}

func main() {}
