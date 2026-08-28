package referencia

func RemoverDuplicados(valores []int) []int {
	vistos := make(map[int]bool)
	resultado := make([]int, 0, len(valores))
	for _, valor := range valores {
		if !vistos[valor] {
			vistos[valor] = true
			resultado = append(resultado, valor)
		}
	}
	return resultado
}
