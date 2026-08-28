package main

// Exercicio: Exercício 97 — Simulador de migrations
//
// Objetivo: Execute migrations em sequência e pare na primeira que retornar erro.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
type Migration func() error

func ExecutarMigrations(migrations []Migration) error {
	panic("TODO: implemente ExecutarMigrations")
}

func main() {}
