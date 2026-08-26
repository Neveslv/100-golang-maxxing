package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCRUDLivros(t *testing.T) {
	servidor := httptest.NewServer(NovoServidorLivros())
	defer servidor.Close()
	corpo := bytes.NewBufferString(`{"titulo":"Go","autor":"Ana"}`)
	post, err := servidor.Client().Post(servidor.URL+"/livros", "application/json", corpo)
	if err != nil {
		t.Fatal(err)
	}
	post.Body.Close()
	if post.StatusCode != http.StatusCreated {
		t.Fatalf("POST status = %d", post.StatusCode)
	}
	putBody := bytes.NewBufferString(`{"titulo":"Go 2","autor":"Ana"}`)
	requisicao, _ := http.NewRequest(http.MethodPut, servidor.URL+"/livros/1", putBody)
	put, err := servidor.Client().Do(requisicao)
	if err != nil {
		t.Fatal(err)
	}
	put.Body.Close()
	if put.StatusCode != http.StatusOK {
		t.Fatalf("PUT status = %d", put.StatusCode)
	}
	get, err := servidor.Client().Get(servidor.URL + "/livros")
	if err != nil {
		t.Fatal(err)
	}
	defer get.Body.Close()
	var livros []Livro
	if err := json.NewDecoder(get.Body).Decode(&livros); err != nil || len(livros) != 1 || livros[0].Titulo != "Go 2" {
		t.Fatalf("livros = %#v, err=%v", livros, err)
	}
	deleteRequest, _ := http.NewRequest(http.MethodDelete, servidor.URL+"/livros/1", nil)
	deleteResponse, err := servidor.Client().Do(deleteRequest)
	if err != nil {
		t.Fatal(err)
	}
	deleteResponse.Body.Close()
	if deleteResponse.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE status = %d", deleteResponse.StatusCode)
	}
}
