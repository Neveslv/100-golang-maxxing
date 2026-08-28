package main

// Exercicio: Exercício 71 — Timeout com select
//
// Objetivo: Cancele a espera por uma mensagem usando time.After quando o prazo terminar.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import (
	_ "errors"
	"time"
)

func AguardarComTimeout(canal <-chan string, timeout time.Duration) (string, error) {
	panic("TODO: implemente AguardarComTimeout")
}

func main() {}
