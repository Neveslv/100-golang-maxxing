package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVerificarLinks(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ok" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer servidor.Close()
	got := VerificarLinks([]string{servidor.URL + "/ok", servidor.URL + "/missing"}, servidor.Client())
	if got[servidor.URL+"/ok"] != http.StatusOK || got[servidor.URL+"/missing"] != http.StatusNotFound {
		t.Fatalf("status = %#v", got)
	}
}
