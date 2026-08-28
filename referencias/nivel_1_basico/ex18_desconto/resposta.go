package referencia

func AplicarDesconto(preco, percentual float64) float64 {
	return preco * (1 - percentual/100)
}
