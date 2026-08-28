package referencia

func MenorEMaior(valores []int) (int, int) {
	if len(valores) == 0 {
		return 0, 0
	}
	menor, maior := valores[0], valores[0]
	for _, valor := range valores[1:] {
		if valor < menor {
			menor = valor
		}
		if valor > maior {
			maior = valor
		}
	}
	return menor, maior
}
