package main

import (
	"sync"
	"testing"
)

func TestInicializador(t *testing.T) {
	var inicializador Inicializador
	chamadas := 0
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			inicializador.Inicializar(func() int {
				mu.Lock()
				defer mu.Unlock()
				chamadas++
				return 42
			})
		}()
	}
	wg.Wait()
	if inicializador.ValorInicializado != 42 || chamadas != 1 {
		t.Fatalf("valor=%d chamadas=%d, want 42 e 1", inicializador.ValorInicializado, chamadas)
	}
}
