package referencia

type Pedido struct {
	EnderecoEntrega string
}

func AtualizarEndereco(pedido *Pedido, endereco string) {
	if pedido != nil {
		pedido.EnderecoEntrega = endereco
	}
}
