package main

// Exercicio: Exercício 80 — Barreira de sincronização
//
// Objetivo: Faça um grupo de goroutines esperar no mesmo ponto antes de prosseguir.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import "sync"

type Barreira struct {
	total    int
	chegadas int
	mu       sync.Mutex
	cond     *sync.Cond
}

func NovaBarreira(total int) *Barreira {
	panic("TODO: implemente NovaBarreira")
}
func (b *Barreira) Aguardar() {
	panic("TODO: implemente Aguardar")
}

func main() {}
