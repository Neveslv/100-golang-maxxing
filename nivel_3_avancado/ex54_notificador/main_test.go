package main

import "testing"

func TestEnviarNotificacao(t *testing.T) {
	if got := EnviarNotificacao(SMS{Numero: "9999"}, "Olá"); got != "SMS para 9999: Olá" {
		t.Fatalf("SMS = %q", got)
	}
	if got := EnviarNotificacao(Email{Endereco: "ana@exemplo.com"}, "Olá"); got != "Email para ana@exemplo.com: Olá" {
		t.Fatalf("Email = %q", got)
	}
}
