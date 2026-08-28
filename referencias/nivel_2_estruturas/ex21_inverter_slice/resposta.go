package referencia

func InverterSlice(valores []int) []int {
	resultado := make([]int, len(valores))
	for i, valor := range valores {
		resultado[len(valores)-1-i] = valor
	}
	return resultado
}
