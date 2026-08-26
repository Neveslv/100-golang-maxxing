package main

import (
	"io"
	"net/http/httptest"
	"testing"
)

func TestSaudacaoHandler(t *testing.T) {
	requisicao := httptest.NewRequest("GET", "/saudacao?nome=Ana", nil)
	resposta := httptest.NewRecorder()
	SaudacaoHandler(resposta, requisicao)
	corpo, _ := io.ReadAll(resposta.Result().Body)
	if string(corpo) != "Olá, Ana!" {
		t.Fatalf("corpo = %q", corpo)
	}
}
