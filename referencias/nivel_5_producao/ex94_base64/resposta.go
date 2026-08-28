package referencia

import "encoding/base64"

func CodificarBase64(texto string) string {
	return base64.StdEncoding.EncodeToString([]byte(texto))
}

func DecodificarBase64(texto string) (string, error) {
	dados, err := base64.StdEncoding.DecodeString(texto)
	return string(dados), err
}
