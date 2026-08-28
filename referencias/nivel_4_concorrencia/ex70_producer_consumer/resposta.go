package referencia

func ProduzirEConsumir(valores []int) []int {
	producao := make(chan int)
	consumo := make(chan int)
	go func() {
		defer close(producao)
		for _, valor := range valores {
			producao <- valor
		}
	}()
	go func() {
		defer close(consumo)
		for valor := range producao {
			consumo <- valor
		}
	}()
	resultado := make([]int, 0, len(valores))
	for valor := range consumo {
		resultado = append(resultado, valor)
	}
	return resultado
}
