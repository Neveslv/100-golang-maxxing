package referencia

import "errors"

type Dicionario interface {
	Buscar(palavra string) (string, error)
}

type DicionarioMemoria struct {
	Termos map[string]string
}

func NovoDicionario(termos map[string]string) Dicionario {
	return DicionarioMemoria{Termos: termos}
}

func (d DicionarioMemoria) Buscar(palavra string) (string, error) {
	definicao, existe := d.Termos[palavra]
	if !existe {
		return "", errors.New("palavra não encontrada")
	}
	return definicao, nil
}

var _ Dicionario = DicionarioMemoria{}
