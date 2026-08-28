package main

// Exercicio: Exercício 83 — Parser JSON
//
// Objetivo: Converta uma string JSON em uma struct Usuario.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import _ "encoding/json"

type Usuario struct {
	Nome  string `json:"nome"`
	Email string `json:"email"`
}

func ParseUsuarioJSON(dados string) (Usuario, error) {
	panic("TODO: implemente ParseUsuarioJSON")
}

func main() {}
