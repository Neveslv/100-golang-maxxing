package main

// Exercicio: Exercício 84 — Gerador JSON
//
// Objetivo: Formate uma struct Usuario como string JSON.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import _ "encoding/json"

type Usuario struct {
	Nome  string `json:"nome"`
	Email string `json:"email"`
}

func UsuarioParaJSON(usuario Usuario) (string, error) {
	panic("TODO: implemente UsuarioParaJSON")
}

func main() {}
