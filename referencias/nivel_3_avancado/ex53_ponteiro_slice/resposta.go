package referencia

func RedimensionarSlice(valores *[]int, tamanho int) {
	if valores == nil {
		return
	}
	if tamanho < 0 {
		tamanho = 0
	}
	if tamanho <= len(*valores) {
		*valores = (*valores)[:tamanho]
		return
	}
	*valores = append(*valores, make([]int, tamanho-len(*valores))...)
}
