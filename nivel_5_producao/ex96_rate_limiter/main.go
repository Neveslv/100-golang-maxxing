package main

// Exercicio: Exercício 96 — Rate limiter
//
// Objetivo: Permita no máximo N requisições em uma janela simples de um segundo.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import (
	"sync"
	"time"
)

type RateLimiter struct {
	mu       sync.Mutex
	limite   int
	inicio   time.Time
	contagem int
}

func NovoRateLimiter(limite int) *RateLimiter {
	panic("TODO: implemente NovoRateLimiter")
}
func (r *RateLimiter) Permitir() bool {
	panic("TODO: implemente Permitir")
}

func main() {}
