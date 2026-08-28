package main

// Exercicio: Exercício 42 — Interface de geometria
//
// Objetivo: Defina Forma com Area e implemente a interface para Quadrado e Circulo.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import _ "math"

type Forma interface{ Area() float64 }
type Quadrado struct{ Lado float64 }

func (q Quadrado) Area() float64 {
	panic("TODO: implemente Area")
}

type Circulo struct{ Raio float64 }

func (c Circulo) Area() float64 {
	panic("TODO: implemente Area")
}

func main() {}
