package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestConsumirAPI(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("dados"))
	}))
	defer servidor.Close()
	if got, err := ConsumirAPI(servidor.URL, servidor.Client()); err != nil || got != "dados" {
		t.Fatalf("resultado = %q, %v", got, err)
	}
}
