package main

// Exercicio: Exercício 90 — Hash de senha
//
// Objetivo: Gere e valide um hash SHA-256 para uma senha; em produção, use KDF apropriado.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import (
	_ "crypto/sha256"
	_ "encoding/hex"
)

func HashSenha(senha string) string {
	panic("TODO: implemente HashSenha")
}
func ValidarSenha(senha, hash string) bool {
	panic("TODO: implemente ValidarSenha")
}

func main() {}
