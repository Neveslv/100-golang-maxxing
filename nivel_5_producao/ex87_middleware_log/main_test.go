package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMiddlewareLog(t *testing.T) {
	var registros []string
	proximo := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	handler := MiddlewareLog(proximo, func(linha string) { registros = append(registros, linha) })
	requisicao := httptest.NewRequest("GET", "/teste", nil)
	handler.ServeHTTP(httptest.NewRecorder(), requisicao)
	if len(registros) != 1 || !strings.Contains(registros[0], "GET /teste") {
		t.Fatalf("registros = %v", registros)
	}
}
