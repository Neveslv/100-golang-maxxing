package referencia

func SomaAteN(n int) int {
	if n < 1 {
		return 0
	}
	soma := 0
	for numero := 1; numero <= n; numero++ {
		soma += numero
	}
	return soma
}
