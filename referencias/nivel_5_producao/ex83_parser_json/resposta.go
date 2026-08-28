package referencia

import "encoding/json"

type Usuario struct {
	Nome  string `json:"nome"`
	Email string `json:"email"`
}

func ParseUsuarioJSON(dados string) (Usuario, error) {
	var usuario Usuario
	err := json.Unmarshal([]byte(dados), &usuario)
	return usuario, err
}
