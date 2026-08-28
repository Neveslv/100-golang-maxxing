package referencia

func SomaDiagonal(matriz [3][3]int) int {
	soma := 0
	for i := 0; i < 3; i++ {
		soma += matriz[i][i]
	}
	return soma
}
