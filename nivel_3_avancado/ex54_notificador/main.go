package main

// Exercicio: Exercício 54 — Notificador
//
// Objetivo: Envie notificações SMS e Email por meio de uma interface e polimorfismo.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import _ "fmt"

type Notificador interface{ Enviar(mensagem string) string }
type SMS struct{ Numero string }

func (s SMS) Enviar(mensagem string) string {
	panic("TODO: implemente Enviar")
}

type Email struct{ Endereco string }

func (e Email) Enviar(mensagem string) string {
	panic("TODO: implemente Enviar")
}
func EnviarNotificacao(notificador Notificador, mensagem string) string {
	panic("TODO: implemente EnviarNotificacao")
}

func main() {}
