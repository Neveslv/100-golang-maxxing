package referencia

func Interseccao(primeiro, segundo []int) []int {
	presentes := make(map[int]bool, len(segundo))
	for _, valor := range segundo {
		presentes[valor] = true
	}
	resultado := make([]int, 0)
	jaAdicionados := make(map[int]bool)
	for _, valor := range primeiro {
		if presentes[valor] && !jaAdicionados[valor] {
			resultado = append(resultado, valor)
			jaAdicionados[valor] = true
		}
	}
	return resultado
}
