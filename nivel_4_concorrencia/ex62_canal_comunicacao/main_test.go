package main

import "testing"

func TestEnviarMensagem(t *testing.T) {
	if got := <-EnviarMensagem("olá pelo canal"); got != "olá pelo canal" {
		t.Fatalf("mensagem = %q", got)
	}
}
