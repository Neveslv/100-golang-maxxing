package main

// Exercicio: Exercício 77 — Map concorrente
//
// Objetivo: Proteja leitura e escrita de um map com sync.RWMutex.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import "sync"

type MapaSeguro struct {
	mu    sync.RWMutex
	dados map[string]int
}

func NovoMapaSeguro() *MapaSeguro {
	panic("TODO: implemente NovoMapaSeguro")
}
func (m *MapaSeguro) Definir(chave string, valor int) {
	panic("TODO: implemente Definir")
}
func (m *MapaSeguro) Obter(chave string) (int, bool) {
	panic("TODO: implemente Obter")
}

func main() {}
