package referencia

func Pipeline(valores []int) []int {
	gerados := make(chan int)
	dobrados := make(chan int)
	go func() {
		defer close(gerados)
		for _, valor := range valores {
			gerados <- valor
		}
	}()
	go func() {
		defer close(dobrados)
		for valor := range gerados {
			dobrados <- valor * 2
		}
	}()
	resultado := make([]int, 0, len(valores))
	for valor := range dobrados {
		resultado = append(resultado, valor)
	}
	return resultado
}
