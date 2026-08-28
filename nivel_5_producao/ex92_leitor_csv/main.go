package main

// Exercicio: Exercício 92 — Leitor CSV
//
// Objetivo: Importe um CSV com cabeçalho nome,idade para um slice de structs Registro.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import (
	_ "encoding/csv"
	_ "os"
	_ "strconv"
)

type Registro struct {
	Nome  string
	Idade int
}

func LerCSV(caminho string) ([]Registro, error) {
	panic("TODO: implemente LerCSV")
}

func main() {}
