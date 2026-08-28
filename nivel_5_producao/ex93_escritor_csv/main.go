package main

// Exercicio: Exercício 93 — Escritor CSV
//
// Objetivo: Exporte um slice de Relatorio para um arquivo CSV com cabeçalho.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import (
	_ "encoding/csv"
	_ "os"
	_ "strconv"
)

type Relatorio struct {
	Nome  string
	Valor float64
}

func EscreverCSV(caminho string, itens []Relatorio) error {
	panic("TODO: implemente EscreverCSV")
}

func main() {}
