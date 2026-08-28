package referencia

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func GravarLogPorData(diretorio string, data time.Time, mensagem string) (string, error) {
	if err := os.MkdirAll(diretorio, 0o755); err != nil {
		return "", err
	}
	caminho := filepath.Join(diretorio, data.Format("2006-01-02")+".log")
	arquivo, err := os.OpenFile(caminho, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return "", err
	}
	defer arquivo.Close()
	if _, err := fmt.Fprintf(arquivo, "%s %s\n", data.Format("15:04:05"), mensagem); err != nil {
		return "", err
	}
	return caminho, nil
}
