package referencia

import (
	"encoding/json"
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
	return &MemoriaUsuarioRepository{proximoID: 1}
}

func (r *MemoriaUsuarioRepository) Salvar(usuario Usuario) Usuario {
	r.mu.Lock()
	defer r.mu.Unlock()
	usuario.ID = r.proximoID
	r.proximoID++
	r.usuarios = append(r.usuarios, usuario)
	return usuario
}

func (r *MemoriaUsuarioRepository) Listar() []Usuario {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]Usuario(nil), r.usuarios...)
}

type UsuarioService struct {
	repositorio UsuarioRepository
}

func NovoUsuarioService(repositorio UsuarioRepository) *UsuarioService {
	return &UsuarioService{repositorio: repositorio}
}

func (s *UsuarioService) Criar(usuario Usuario) Usuario {
	return s.repositorio.Salvar(usuario)
}

func (s *UsuarioService) Listar() []Usuario {
	return s.repositorio.Listar()
}

func NovoUsuarioHandler(servico *UsuarioService) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(servico.Listar())
		case http.MethodPost:
			var usuario Usuario
			if err := json.NewDecoder(r.Body).Decode(&usuario); err != nil {
				http.Error(w, "JSON inválido", http.StatusBadRequest)
				return
			}
			usuario = servico.Criar(usuario)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(usuario)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
}

var _ UsuarioRepository = (*MemoriaUsuarioRepository)(nil)
