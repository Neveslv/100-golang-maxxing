package referencia

import (
	"bufio"
	"os"
)

func ContarLinhas(caminho string) (int, error) {
	arquivo, err := os.Open(caminho)
	if err != nil {
		return 0, err
	}
	defer arquivo.Close()
	scanner := bufio.NewScanner(arquivo)
	linhas := 0
	for scanner.Scan() {
		linhas++
	}
	if err := scanner.Err(); err != nil {
		return 0, err
	}
	return linhas, nil
}
