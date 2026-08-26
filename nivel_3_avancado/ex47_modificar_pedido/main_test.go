package main

import "testing"

func TestAtualizarEndereco(t *testing.T) {
	pedido := &Pedido{EnderecoEntrega: "Rua A"}
	AtualizarEndereco(pedido, "Rua B")
	if pedido.EnderecoEntrega != "Rua B" {
		t.Fatalf("endereço = %q, want Rua B", pedido.EnderecoEntrega)
	}
}
