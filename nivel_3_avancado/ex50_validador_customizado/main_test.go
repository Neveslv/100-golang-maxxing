package main

import "testing"

func TestValidarFormulario(t *testing.T) {
	if err := ValidarFormulario(Formulario{Nome: "Ana", Email: "ana@exemplo.com"}); err != nil {
		t.Fatal(err)
	}
	if err := ValidarFormulario(Formulario{Nome: "", Email: "ana@exemplo.com"}); err == nil {
		t.Fatal("nome vazio deveria falhar")
	}
	if err := ValidarFormulario(Formulario{Nome: "Ana", Email: "ana"}); err == nil {
		t.Fatal("e-mail sem @ deveria falhar")
	}
}
