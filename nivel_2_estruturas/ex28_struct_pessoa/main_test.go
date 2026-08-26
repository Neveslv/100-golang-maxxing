package main

import "testing"

func TestPessoaEhMaiorDeIdade(t *testing.T) {
	if !(Pessoa{Nome: "Ana", Idade: 18}).EhMaiorDeIdade() {
		t.Fatal("idade 18 deveria ser maioridade")
	}
	if (Pessoa{Idade: 17}).EhMaiorDeIdade() {
		t.Fatal("idade 17 não deveria ser maioridade")
	}
}
