package main

import "testing"

func TestContaBancaria(t *testing.T) {
	conta := &ContaBancaria{}
	if err := conta.Depositar(100); err != nil {
		t.Fatal(err)
	}
	if err := conta.Sacar(40); err != nil {
		t.Fatal(err)
	}
	if conta.Saldo != 60 {
		t.Fatalf("saldo = %v, want 60", conta.Saldo)
	}
	if err := conta.Sacar(61); err == nil {
		t.Fatal("saque acima do saldo deveria falhar")
	}
	if err := conta.Depositar(0); err == nil {
		t.Fatal("depósito zero deveria falhar")
	}
}
