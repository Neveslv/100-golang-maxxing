package referencia

import (
	"fmt"
	"io"
	"net/http"
)

func ConsumirAPI(url string, client *http.Client) (string, error) {
	if client == nil {
		client = http.DefaultClient
	}
	resposta, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer resposta.Body.Close()
	if resposta.StatusCode < 200 || resposta.StatusCode >= 300 {
		return "", fmt.Errorf("status HTTP inesperado: %s", resposta.Status)
	}
	corpo, err := io.ReadAll(resposta.Body)
	return string(corpo), err
}
