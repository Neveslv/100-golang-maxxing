package referencia

import "sync"

func IncrementarComMutex(repeticoes, quantidade int) int {
	if repeticoes <= 0 || quantidade <= 0 {
		return 0
	}
	var mu sync.Mutex
	var total int
	var wg sync.WaitGroup
	for i := 0; i < quantidade; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < repeticoes; j++ {
				mu.Lock()
				total++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return total
}
