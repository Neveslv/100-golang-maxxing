package main

// Exercicio: Exercício 56 — Erro de timeout
//
// Objetivo: Simule uma operação e retorne o erro customizado Prazo Excedido quando a duração ultrapassar o prazo.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import "time"

type ErroPrazoExcedido struct{}

func (ErroPrazoExcedido) Error() string {
	panic("TODO: implemente Error")
}
func ExecutarComPrazo(duracao, prazo time.Duration) error {
	panic("TODO: implemente ExecutarComPrazo")
}

func main() {}
