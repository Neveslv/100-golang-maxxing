package referencia

func Media(valores []float64) float64 {
	if len(valores) == 0 {
		return 0
	}
	soma := 0.0
	for _, valor := range valores {
		soma += valor
	}
	return soma / float64(len(valores))
}
