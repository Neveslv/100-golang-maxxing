package main

import (
	"sync"
	"testing"
)

func TestContadorAtomico(t *testing.T) {
	var contador ContadorAtomico
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			contador.Incrementar()
		}()
	}
	wg.Wait()
	if got := contador.Valor(); got != 100 {
		t.Fatalf("Valor() = %d, want 100", got)
	}
}
