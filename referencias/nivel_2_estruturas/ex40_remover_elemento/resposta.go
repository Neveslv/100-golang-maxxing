package referencia

func RemoverElemento(valores []int, indice int) []int {
	if indice < 0 || indice >= len(valores) {
		return append([]int(nil), valores...)
	}
	resultado := make([]int, 0, len(valores)-1)
	resultado = append(resultado, valores[:indice]...)
	resultado = append(resultado, valores[indice+1:]...)
	return resultado
}
