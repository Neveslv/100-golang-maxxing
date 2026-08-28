package referencia

func FatorialNoPonteiro(valor *int) {
	if valor == nil {
		return
	}
	if *valor < 0 {
		*valor = 0
		return
	}
	original := *valor
	resultado := 1
	for i := 2; i <= original; i++ {
		resultado *= i
	}
	*valor = resultado
}
