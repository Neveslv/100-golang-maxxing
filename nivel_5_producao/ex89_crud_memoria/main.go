package main

// Exercicio: Exercício 89 — CRUD em memória
//
// Objetivo: Implemente GET, POST, PUT e DELETE para livros mantidos em memória.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import (
	_ "encoding/json"
	"net/http"
	_ "sort"
	_ "strconv"
	_ "strings"
	"sync"
)

type Livro struct {
	ID     int    `json:"id"`
	Titulo string `json:"titulo"`
	Autor  string `json:"autor"`
}
type Biblioteca struct {
	mu        sync.RWMutex
	livros    map[int]Livro
	proximoID int
}

func NovaBiblioteca() *Biblioteca {
	panic("TODO: implemente NovaBiblioteca")
}
func (b *Biblioteca) Criar(livro Livro) Livro {
	panic("TODO: implemente Criar")
}
func (b *Biblioteca) Listar() []Livro {
	panic("TODO: implemente Listar")
}
func (b *Biblioteca) Atualizar(id int, livro Livro) (Livro, bool) {
	panic("TODO: implemente Atualizar")
}
func (b *Biblioteca) Excluir(id int) bool {
	panic("TODO: implemente Excluir")
}
func NovoServidorLivros() http.Handler {
	panic("TODO: implemente NovoServidorLivros")
}
func responderJSON(w http.ResponseWriter, status int, valor any) {
	panic("TODO: implemente responderJSON")
}

func main() {}
