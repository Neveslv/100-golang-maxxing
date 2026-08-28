package referencia

func FiltrarPares(valores []int) []int {
	resultado := make([]int, 0, len(valores))
	for _, valor := range valores {
		if valor%2 == 0 {
			resultado = append(resultado, valor)
		}
	}
	return resultado
}
