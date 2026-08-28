package main

// Exercicio: Exercício 100 — Arquitetura limpa
//
// Objetivo: Una repositório, serviço de domínio e handler HTTP por interfaces, mantendo as camadas desacopladas.
//
// Implemente a funcao ou os tipos abaixo conforme o objetivo do exercicio.
import (
	_ "encoding/json"
	"net/http"
	"sync"
)

type Usuario struct {
	ID   int    `json:"id"`
	Nome string `json:"nome"`
}
type UsuarioRepository interface {
	Salvar(Usuario) Usuario
	Listar() []Usuario
}
type MemoriaUsuarioRepository struct {
	mu        sync.RWMutex
	usuarios  []Usuario
	proximoID int
}

func NovoMemoriaUsuarioRepository() *MemoriaUsuarioRepository {
	panic("TODO: implemente NovoMemoriaUsuarioRepository")
}
func (r *MemoriaUsuarioRepository) Salvar(usuario Usuario) Usuario {
	panic("TODO: implemente Salvar")
}
func (r *MemoriaUsuarioRepository) Listar() []Usuario {
	panic("TODO: implemente Listar")
}

type UsuarioService struct{ repositorio UsuarioRepository }

func NovoUsuarioService(repositorio UsuarioRepository) *UsuarioService {
	panic("TODO: implemente NovoUsuarioService")
}
func (s *UsuarioService) Criar(usuario Usuario) Usuario {
	panic("TODO: implemente Criar")
}
func (s *UsuarioService) Listar() []Usuario {
	panic("TODO: implemente Listar")
}
func NovoUsuarioHandler(servico *UsuarioService) http.Handler {
	panic("TODO: implemente NovoUsuarioHandler")
}

var _ UsuarioRepository = (*MemoriaUsuarioRepository)(nil)

func main() {}
