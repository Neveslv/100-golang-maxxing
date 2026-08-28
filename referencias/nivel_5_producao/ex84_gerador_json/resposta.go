package referencia

import "encoding/json"

type Usuario struct {
	Nome  string `json:"nome"`
	Email string `json:"email"`
}

func UsuarioParaJSON(usuario Usuario) (string, error) {
	dados, err := json.Marshal(usuario)
	return string(dados), err
}
