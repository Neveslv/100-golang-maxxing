package main

import (
	"testing"
	"time"
)

func TestExecutarAteSinal(t *testing.T) {
	parar := make(chan struct{})
	valores := ExecutarAteSinal(parar)
	select {
	case <-valores:
	case <-time.After(time.Second):
		t.Fatal("a goroutine não produziu valor")
	}
	close(parar)
	select {
	case _, ok := <-valores:
		for ok {
			_, ok = <-valores
		}
	case <-time.After(time.Second):
		t.Fatal("o canal não foi encerrado após o sinal")
	}
}
