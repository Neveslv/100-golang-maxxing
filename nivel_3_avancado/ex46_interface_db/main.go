package main

// Exercicio: Exercício 46 — Interface DB
//
// Objetivo: Defina DB com Salvar e Buscar e implemente uma versão em memória.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import _ "errors"

type DB interface {
	Salvar(chave, valor string) error
	Buscar(chave string) (string, error)
}
type MemoriaDB struct{ dados map[string]string }

func NovaMemoriaDB() *MemoriaDB {
	panic("TODO: implemente NovaMemoriaDB")
}
func (db *MemoriaDB) Salvar(chave, valor string) error {
	panic("TODO: implemente Salvar")
}
func (db *MemoriaDB) Buscar(chave string) (string, error) {
	panic("TODO: implemente Buscar")
}

var _ DB = (*MemoriaDB)(nil)

func main() {}
