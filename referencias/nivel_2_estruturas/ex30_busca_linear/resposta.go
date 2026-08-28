package referencia

func BuscaLinear(valores []int, alvo int) int {
	for indice, valor := range valores {
		if valor == alvo {
			return indice
		}
	}
	return -1
}
