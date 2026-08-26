package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestValidarToken(t *testing.T) {
	requisicao := httptest.NewRequest("GET", "/", nil)
	requisicao.Header.Set("Authorization", "Bearer abc")
	if !ValidarToken(requisicao, "abc") {
		t.Fatal("token válido deveria ser aceito")
	}
	requisicao.Header.Set("Authorization", "Basic abc")
	if ValidarToken(requisicao, "abc") {
		t.Fatal("esquema diferente deveria ser rejeitado")
	}
	proximo := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	resposta := httptest.NewRecorder()
	MiddlewareToken(proximo, "abc").ServeHTTP(resposta, httptest.NewRequest("GET", "/", nil))
	if resposta.Code != http.StatusUnauthorized {
		t.Fatalf("status sem token = %d", resposta.Code)
	}
}
