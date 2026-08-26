package main

import (
	"testing"
	"time"
)

func TestAguardarComTimeout(t *testing.T) {
	canal := make(chan string, 1)
	canal <- "ok"
	if got, err := AguardarComTimeout(canal, time.Second); err != nil || got != "ok" {
		t.Fatalf("resultado = %q, %v", got, err)
	}
	if _, err := AguardarComTimeout(make(chan string), 2*time.Millisecond); err == nil {
		t.Fatal("espera deveria expirar")
	}
}
