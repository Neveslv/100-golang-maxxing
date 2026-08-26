package main

import (
	"errors"
	"testing"
	"time"
)

func TestExecutarComPrazo(t *testing.T) {
	if err := ExecutarComPrazo(10*time.Millisecond, 20*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	err := ExecutarComPrazo(30*time.Millisecond, 20*time.Millisecond)
	var alvo ErroPrazoExcedido
	if !errors.As(err, &alvo) || err.Error() != "Prazo Excedido" {
		t.Fatalf("erro = %v, want ErroPrazoExcedido", err)
	}
}
