package main

import "testing"

func TestCriarOperacao(t *testing.T) {
	operacao, err := CriarOperacao('*')
	if err != nil || operacao(4, 5) != 20 {
		t.Fatalf("operação = %v, %v; want 20, nil", operacao(4, 5), err)
	}
	if _, err := CriarOperacao('%'); err == nil {
		t.Fatal("operador desconhecido deveria falhar")
	}
}
