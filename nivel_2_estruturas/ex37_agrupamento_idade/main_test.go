package main

import "testing"

func TestAgruparPorFaixa(t *testing.T) {
	grupos := AgruparPorFaixa([]Pessoa{{"Ana", 10}, {"Bia", 18}, {"Caio", 60}})
	if len(grupos["0-17"]) != 1 || len(grupos["18-59"]) != 1 || len(grupos["60+"]) != 1 {
		t.Fatalf("grupos inesperados: %#v", grupos)
	}
	if grupos["18-59"][0].Nome != "Bia" {
		t.Fatal("Bia deveria estar na faixa 18-59")
	}
}
