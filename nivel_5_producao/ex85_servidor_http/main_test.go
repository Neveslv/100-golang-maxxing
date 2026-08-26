package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNovoServidorPing(t *testing.T) {
	servidor := httptest.NewServer(NovoServidorPing())
	defer servidor.Close()
	resposta, err := servidor.Client().Get(servidor.URL + "/ping")
	if err != nil {
		t.Fatal(err)
	}
	defer resposta.Body.Close()
	corpo, _ := io.ReadAll(resposta.Body)
	if resposta.StatusCode != http.StatusOK || string(corpo) != "pong" {
		t.Fatalf("status=%d corpo=%q", resposta.StatusCode, corpo)
	}
}
