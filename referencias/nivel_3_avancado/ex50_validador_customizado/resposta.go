package referencia

import (
	"errors"
	"strings"
)

type Validador interface {
	Validar() error
}

type Formulario struct {
	Nome  string
	Email string
}

func (f Formulario) Validar() error {
	if strings.TrimSpace(f.Nome) == "" {
		return errors.New("nome obrigatório")
	}
	if !strings.Contains(f.Email, "@") {
		return errors.New("e-mail inválido")
	}
	return nil
}

func ValidarFormulario(v Validador) error {
	if v == nil {
		return errors.New("validador inexistente")
	}
	return v.Validar()
}
