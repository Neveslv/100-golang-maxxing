package referencia

import "sync"

func FanIn(canais ...<-chan int) <-chan int {
	saida := make(chan int)
	var wg sync.WaitGroup
	for _, canal := range canais {
		wg.Add(1)
		go func(entrada <-chan int) {
			defer wg.Done()
			for valor := range entrada {
				saida <- valor
			}
		}(canal)
	}
	go func() {
		wg.Wait()
		close(saida)
	}()
	return saida
}
