package main

import (
	"sync"
	"testing"
)

func TestMapaSeguro(t *testing.T) {
	mapa := NovoMapaSeguro()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(valor int) {
			defer wg.Done()
			mapa.Definir("contador", valor)
		}(i)
	}
	wg.Wait()
	if _, existe := mapa.Obter("contador"); !existe {
		t.Fatal("a chave deveria existir")
	}
}
