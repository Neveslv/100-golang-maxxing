package main

// Exercicio: Exercício 59 — Busca em dicionário
//
// Objetivo: Defina uma interface de dicionário e retorne erro quando a palavra não existir.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import _ "errors"

type Dicionario interface {
	Buscar(palavra string) (string, error)
}
type DicionarioMemoria struct{ Termos map[string]string }

func NovoDicionario(termos map[string]string) Dicionario {
	panic("TODO: implemente NovoDicionario")
}
func (d DicionarioMemoria) Buscar(palavra string) (string, error) {
	panic("TODO: implemente Buscar")
}

var _ Dicionario = DicionarioMemoria{}

func main() {}
