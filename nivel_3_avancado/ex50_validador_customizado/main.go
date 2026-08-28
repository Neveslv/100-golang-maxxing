package main

// Exercicio: Exercício 50 — Validador customizado
//
// Objetivo: Crie a interface Validador e um Formulario que valide nome e e-mail.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import (
	_ "errors"
	_ "strings"
)

type Validador interface{ Validar() error }
type Formulario struct {
	Nome  string
	Email string
}

func (f Formulario) Validar() error {
	panic("TODO: implemente Validar")
}
func ValidarFormulario(v Validador) error {
	panic("TODO: implemente ValidarFormulario")
}

func main() {}
