package referencia

import "sync"

func SomaEmDuasGoroutines(valores []int) int {
	meio := len(valores) / 2
	resultados := make(chan int, 2)
	var wg sync.WaitGroup
	somar := func(parte []int) {
		defer wg.Done()
		soma := 0
		for _, valor := range parte {
			soma += valor
		}
		resultados <- soma
	}
	wg.Add(2)
	go somar(valores[:meio])
	go somar(valores[meio:])
	wg.Wait()
	close(resultados)
	soma := 0
	for valor := range resultados {
		soma += valor
	}
	return soma
}
