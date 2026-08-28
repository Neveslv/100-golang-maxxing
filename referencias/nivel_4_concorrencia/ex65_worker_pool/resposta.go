package referencia

import "sync"

func WorkerPool(jobs []int, quantidade int) []int {
	if quantidade < 1 {
		quantidade = 1
	}
	resultados := make([]int, len(jobs))
	type poolJob struct {
		indice int
		valor  int
	}
	canal := make(chan poolJob)
	var wg sync.WaitGroup
	for i := 0; i < quantidade; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range canal {
				resultados[job.indice] = job.valor * 2
			}
		}()
	}
	go func() {
		for indice, valor := range jobs {
			canal <- poolJob{indice: indice, valor: valor}
		}
		close(canal)
	}()
	wg.Wait()
	return resultados
}
