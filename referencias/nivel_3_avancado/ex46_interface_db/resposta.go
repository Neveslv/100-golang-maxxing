package referencia

import "errors"

type DB interface {
	Salvar(chave, valor string) error
	Buscar(chave string) (string, error)
}

type MemoriaDB struct {
	dados map[string]string
}

func NovaMemoriaDB() *MemoriaDB {
	return &MemoriaDB{dados: make(map[string]string)}
}

func (db *MemoriaDB) Salvar(chave, valor string) error {
	if db == nil {
		return errors.New("banco inexistente")
	}
	db.dados[chave] = valor
	return nil
}

func (db *MemoriaDB) Buscar(chave string) (string, error) {
	if db == nil {
		return "", errors.New("banco inexistente")
	}
	valor, existe := db.dados[chave]
	if !existe {
		return "", errors.New("chave não encontrada")
	}
	return valor, nil
}

var _ DB = (*MemoriaDB)(nil)
