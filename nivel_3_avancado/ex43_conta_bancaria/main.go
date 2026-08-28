package main

// Exercicio: Exercício 43 — Conta bancária
//
// Objetivo: Crie uma conta com métodos de ponteiro Depositar e Sacar, validando valores e saldo.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import _ "errors"

type ContaBancaria struct{ Saldo float64 }

func (c *ContaBancaria) Depositar(valor float64) error {
	panic("TODO: implemente Depositar")
}
func (c *ContaBancaria) Sacar(valor float64) error {
	panic("TODO: implemente Sacar")
}

func main() {}
