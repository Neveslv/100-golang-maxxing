package referencia

import "sync"

func IncrementarConcorrente(repeticoes int) int {
	if repeticoes <= 0 {
		return 0
	}
	var mu sync.Mutex
	var total int
	var wg sync.WaitGroup
	for i := 0; i < repeticoes; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			total++
			mu.Unlock()
		}()
	}
	wg.Wait()
	return total
}
