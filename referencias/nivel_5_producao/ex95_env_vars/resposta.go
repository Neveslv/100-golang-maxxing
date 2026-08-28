package referencia

import "os"

func LerEnv(nome, padrao string) string {
	valor := os.Getenv(nome)
	if valor == "" {
		return padrao
	}
	return valor
}
