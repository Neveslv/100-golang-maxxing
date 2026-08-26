package main

import (
	"context"
	"testing"
	"time"
)

func TestTrabalharComContexto(t *testing.T) {
	ctx, cancelar := context.WithCancel(context.Background())
	canal := TrabalharComContexto(ctx, 100000)
	select {
	case <-canal:
		cancelar()
	case <-time.After(time.Second):
		cancelar()
		t.Fatal("a goroutine não produziu valor")
	}
	select {
	case _, ok := <-canal:
		for ok {
			_, ok = <-canal
		}
	case <-time.After(time.Second):
		t.Fatal("a goroutine não encerrou após cancelamento")
	}
}
