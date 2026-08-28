package referencia

import (
	"encoding/csv"
	"os"
	"strconv"
)

type Relatorio struct {
	Nome  string
	Valor float64
}

func EscreverCSV(caminho string, itens []Relatorio) error {
	arquivo, err := os.Create(caminho)
	if err != nil {
		return err
	}
	defer arquivo.Close()
	escritor := csv.NewWriter(arquivo)
	if err := escritor.Write([]string{"nome", "valor"}); err != nil {
		return err
	}
	for _, item := range itens {
		if err := escritor.Write([]string{item.Nome, strconv.FormatFloat(item.Valor, 'f', -1, 64)}); err != nil {
			return err
		}
	}
	escritor.Flush()
	return escritor.Error()
}
