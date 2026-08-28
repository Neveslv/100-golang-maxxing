package referencia

func FiltrarDinamico(valores []int, filtro func(int) bool) []int {
	resultado := make([]int, 0)
	for _, valor := range valores {
		if filtro != nil && filtro(valor) {
			resultado = append(resultado, valor)
		}
	}
	return resultado
}
