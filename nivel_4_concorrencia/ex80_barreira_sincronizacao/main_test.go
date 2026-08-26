package main

import (
	"testing"
	"time"
)

func TestBarreira(t *testing.T) {
	barreira := NovaBarreira(3)
	passaram := make(chan struct{}, 3)
	for i := 0; i < 3; i++ {
		go func() {
			barreira.Aguardar()
			passaram <- struct{}{}
		}()
	}
	for i := 0; i < 3; i++ {
		select {
		case <-passaram:
		case <-time.After(time.Second):
			t.Fatal("nem todas as goroutines passaram pela barreira")
		}
	}
}
