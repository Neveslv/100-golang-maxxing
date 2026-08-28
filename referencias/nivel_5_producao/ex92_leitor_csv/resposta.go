package referencia

import (
	"encoding/csv"
	"os"
	"strconv"
)

type Registro struct {
	Nome  string
	Idade int
}

func LerCSV(caminho string) ([]Registro, error) {
	arquivo, err := os.Open(caminho)
	if err != nil {
		return nil, err
	}
	defer arquivo.Close()
	linhas, err := csv.NewReader(arquivo).ReadAll()
	if err != nil {
		return nil, err
	}
	registros := make([]Registro, 0)
	for indice, linha := range linhas {
		if indice == 0 {
			continue
		}
		if len(linha) != 2 {
			continue
		}
		idade, err := strconv.Atoi(linha[1])
		if err != nil {
			return nil, err
		}
		registros = append(registros, Registro{Nome: linha[0], Idade: idade})
	}
	return registros, nil
}
