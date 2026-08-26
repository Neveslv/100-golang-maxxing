package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestArquiteturaLimpa(t *testing.T) {
	repositorio := NovoMemoriaUsuarioRepository()
	servico := NovoUsuarioService(repositorio)
	servidor := httptest.NewServer(NovoUsuarioHandler(servico))
	defer servidor.Close()
	post, err := servidor.Client().Post(servidor.URL, "application/json", bytes.NewBufferString(`{"nome":"Ana"}`))
	if err != nil {
		t.Fatal(err)
	}
	post.Body.Close()
	if post.StatusCode != http.StatusCreated {
		t.Fatalf("POST status = %d", post.StatusCode)
	}
	get, err := servidor.Client().Get(servidor.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer get.Body.Close()
	var usuarios []Usuario
	if err := json.NewDecoder(get.Body).Decode(&usuarios); err != nil || len(usuarios) != 1 || usuarios[0].ID != 1 {
		t.Fatalf("usuarios = %#v, err=%v", usuarios, err)
	}
}
