package referencia

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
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
	return &Biblioteca{livros: make(map[int]Livro), proximoID: 1}
}

func (b *Biblioteca) Criar(livro Livro) Livro {
	b.mu.Lock()
	defer b.mu.Unlock()
	livro.ID = b.proximoID
	b.proximoID++
	b.livros[livro.ID] = livro
	return livro
}

func (b *Biblioteca) Listar() []Livro {
	b.mu.RLock()
	defer b.mu.RUnlock()
	lista := make([]Livro, 0, len(b.livros))
	for _, livro := range b.livros {
		lista = append(lista, livro)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].ID < lista[j].ID })
	return lista
}

func (b *Biblioteca) Atualizar(id int, livro Livro) (Livro, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, existe := b.livros[id]; !existe {
		return Livro{}, false
	}
	livro.ID = id
	b.livros[id] = livro
	return livro, true
}

func (b *Biblioteca) Excluir(id int) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, existe := b.livros[id]; !existe {
		return false
	}
	delete(b.livros, id)
	return true
}

func NovoServidorLivros() http.Handler {
	biblioteca := NovaBiblioteca()
	mux := http.NewServeMux()
	mux.HandleFunc("/livros", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			responderJSON(w, http.StatusOK, biblioteca.Listar())
		case http.MethodPost:
			var livro Livro
			if err := json.NewDecoder(r.Body).Decode(&livro); err != nil {
				http.Error(w, "JSON inválido", http.StatusBadRequest)
				return
			}
			responderJSON(w, http.StatusCreated, biblioteca.Criar(livro))
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
	mux.HandleFunc("/livros/", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/livros/"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		switch r.Method {
		case http.MethodPut:
			var livro Livro
			if err := json.NewDecoder(r.Body).Decode(&livro); err != nil {
				http.Error(w, "JSON inválido", http.StatusBadRequest)
				return
			}
			atualizado, existe := biblioteca.Atualizar(id, livro)
			if !existe {
				http.NotFound(w, r)
				return
			}
			responderJSON(w, http.StatusOK, atualizado)
		case http.MethodDelete:
			if !biblioteca.Excluir(id) {
				http.NotFound(w, r)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
	return mux
}

func responderJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}
