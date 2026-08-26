package main

func nivel5() []Exercise {
	return []Exercise{
		{
			Path:        "nivel_5_producao/ex81_escrita_arquivo",
			Title:       "Exercício 81 — Escrita em arquivo",
			Description: "Crie ou sobrescreva um arquivo txt e escreva uma tarefa por linha.",
			Response: code(`package main

import (
	"os"
	"strings"
)

func EscreverTarefas(caminho string, tarefas []string) error {
	conteudo := strings.Join(tarefas, "\n")
	return os.WriteFile(caminho, []byte(conteudo), 0o644)
}
`),
			Tests: code(`package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEscreverTarefas(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "tarefas.txt")
	if err := EscreverTarefas(caminho, []string{"estudar Go", "escrever testes"}); err != nil {
		t.Fatal(err)
	}
	conteudo, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	if string(conteudo) != "estudar Go\nescrever testes" {
		t.Fatalf("conteúdo = %q", conteudo)
	}
}
`),
		},
		{
			Path:        "nivel_5_producao/ex82_leitura_arquivo",
			Title:       "Exercício 82 — Leitura de arquivo",
			Description: "Leia um arquivo txt e conte suas linhas usando um scanner.",
			Response: code(`package main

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
`),
			Tests: code(`package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestContarLinhas(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "entrada.txt")
	if err := os.WriteFile(caminho, []byte("a\nb\nc"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := ContarLinhas(caminho); err != nil || got != 3 {
		t.Fatalf("ContarLinhas() = %d, %v; want 3, nil", got, err)
	}
}
`),
		},
		{
			Path:        "nivel_5_producao/ex83_parser_json",
			Title:       "Exercício 83 — Parser JSON",
			Description: "Converta uma string JSON em uma struct Usuario.",
			Response: code(`package main

import "encoding/json"

type Usuario struct {
	Nome  string ` + "`" + `json:"nome"` + "`" + `
	Email string ` + "`" + `json:"email"` + "`" + `
}

func ParseUsuarioJSON(dados string) (Usuario, error) {
	var usuario Usuario
	err := json.Unmarshal([]byte(dados), &usuario)
	return usuario, err
}
`),
			Tests: code(`package main

import "testing"

func TestParseUsuarioJSON(t *testing.T) {
	usuario, err := ParseUsuarioJSON(` + "`" + `{"nome":"Ana","email":"ana@exemplo.com"}` + "`" + `)
	if err != nil || usuario.Nome != "Ana" || usuario.Email != "ana@exemplo.com" {
		t.Fatalf("usuario = %#v, err=%v", usuario, err)
	}
	if _, err := ParseUsuarioJSON("{"); err == nil {
		t.Fatal("JSON inválido deveria retornar erro")
	}
}
`),
		},
		{
			Path:        "nivel_5_producao/ex84_gerador_json",
			Title:       "Exercício 84 — Gerador JSON",
			Description: "Formate uma struct Usuario como string JSON.",
			Response: code(`package main

import "encoding/json"

type Usuario struct {
	Nome  string ` + "`" + `json:"nome"` + "`" + `
	Email string ` + "`" + `json:"email"` + "`" + `
}

func UsuarioParaJSON(usuario Usuario) (string, error) {
	dados, err := json.Marshal(usuario)
	return string(dados), err
}
`),
			Tests: code(`package main

import "testing"

func TestUsuarioParaJSON(t *testing.T) {
	got, err := UsuarioParaJSON(Usuario{Nome: "Bia", Email: "bia@exemplo.com"})
	if err != nil {
		t.Fatal(err)
	}
	if got != ` + "`" + `{"nome":"Bia","email":"bia@exemplo.com"}` + "`" + ` {
		t.Fatalf("JSON = %q", got)
	}
}
`),
		},
		{
			Path:        "nivel_5_producao/ex85_servidor_http",
			Title:       "Exercício 85 — Servidor HTTP",
			Description: "Crie um handler e um servidor com a rota /ping respondendo pong.",
			Response: code(`package main

import (
	"fmt"
	"net/http"
)

func PingHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/ping" {
		http.NotFound(w, r)
		return
	}
	fmt.Fprint(w, "pong")
}

func NovoServidorPing() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/ping", PingHandler)
	return mux
}
`),
			Tests: code(`package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNovoServidorPing(t *testing.T) {
	servidor := httptest.NewServer(NovoServidorPing())
	defer servidor.Close()
	resposta, err := servidor.Client().Get(servidor.URL + "/ping")
	if err != nil {
		t.Fatal(err)
	}
	defer resposta.Body.Close()
	corpo, _ := io.ReadAll(resposta.Body)
	if resposta.StatusCode != http.StatusOK || string(corpo) != "pong" {
		t.Fatalf("status=%d corpo=%q", resposta.StatusCode, corpo)
	}
}
`),
		},
		{
			Path:        "nivel_5_producao/ex86_endpoint_query",
			Title:       "Exercício 86 — Endpoint com query string",
			Description: "Crie /saudacao lendo ?nome= e respondendo uma saudação personalizada.",
			Response: code(`package main

import (
	"fmt"
	"net/http"
	"strings"
)

func SaudacaoHandler(w http.ResponseWriter, r *http.Request) {
	nome := strings.TrimSpace(r.URL.Query().Get("nome"))
	if nome == "" {
		nome = "visitante"
	}
	fmt.Fprintf(w, "Olá, %s!", nome)
}

func NovoServidorSaudacao() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/saudacao", SaudacaoHandler)
	return mux
}
`),
			Tests: code(`package main

import (
	"io"
	"net/http/httptest"
	"testing"
)

func TestSaudacaoHandler(t *testing.T) {
	requisicao := httptest.NewRequest("GET", "/saudacao?nome=Ana", nil)
	resposta := httptest.NewRecorder()
	SaudacaoHandler(resposta, requisicao)
	corpo, _ := io.ReadAll(resposta.Result().Body)
	if string(corpo) != "Olá, Ana!" {
		t.Fatalf("corpo = %q", corpo)
	}
}
`),
		},
		{
			Path:        "nivel_5_producao/ex87_middleware_log",
			Title:       "Exercício 87 — Middleware de log",
			Description: "Registre método, caminho e tempo de execução ao redor de um handler HTTP.",
			Response: code(`package main

import (
	"fmt"
	"net/http"
	"time"
)

func MiddlewareLog(proximo http.Handler, registrar func(string)) http.Handler {
	if registrar == nil {
		registrar = func(string) {}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		proximo.ServeHTTP(w, r)
		registrar(fmt.Sprintf("%s %s %s", r.Method, r.URL.Path, time.Since(inicio)))
	})
}
`),
			Tests: code(`package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMiddlewareLog(t *testing.T) {
	var registros []string
	proximo := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	handler := MiddlewareLog(proximo, func(linha string) { registros = append(registros, linha) })
	requisicao := httptest.NewRequest("GET", "/teste", nil)
	handler.ServeHTTP(httptest.NewRecorder(), requisicao)
	if len(registros) != 1 || !strings.Contains(registros[0], "GET /teste") {
		t.Fatalf("registros = %v", registros)
	}
}
`),
		},
		{
			Path:        "nivel_5_producao/ex88_consumir_api",
			Title:       "Exercício 88 — Consumir API",
			Description: "Faça uma requisição GET, valide o status e devolva o corpo da API.",
			Response: code(`package main

import (
	"fmt"
	"io"
	"net/http"
)

func ConsumirAPI(url string, client *http.Client) (string, error) {
	if client == nil {
		client = http.DefaultClient
	}
	resposta, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer resposta.Body.Close()
	if resposta.StatusCode < 200 || resposta.StatusCode >= 300 {
		return "", fmt.Errorf("status HTTP inesperado: %s", resposta.Status)
	}
	corpo, err := io.ReadAll(resposta.Body)
	return string(corpo), err
}
`),
			Tests: code(`package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestConsumirAPI(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("dados"))
	}))
	defer servidor.Close()
	if got, err := ConsumirAPI(servidor.URL, servidor.Client()); err != nil || got != "dados" {
		t.Fatalf("resultado = %q, %v", got, err)
	}
}
`),
		},
		{
			Path:        "nivel_5_producao/ex89_crud_memoria",
			Title:       "Exercício 89 — CRUD em memória",
			Description: "Implemente GET, POST, PUT e DELETE para livros mantidos em memória.",
			Response: code(`package main

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
)

type Livro struct {
	ID     int    ` + "`" + `json:"id"` + "`" + `
	Titulo string ` + "`" + `json:"titulo"` + "`" + `
	Autor  string ` + "`" + `json:"autor"` + "`" + `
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
`),
			Tests: code(`package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCRUDLivros(t *testing.T) {
	servidor := httptest.NewServer(NovoServidorLivros())
	defer servidor.Close()
	corpo := bytes.NewBufferString(` + "`" + `{"titulo":"Go","autor":"Ana"}` + "`" + `)
	post, err := servidor.Client().Post(servidor.URL+"/livros", "application/json", corpo)
	if err != nil {
		t.Fatal(err)
	}
	post.Body.Close()
	if post.StatusCode != http.StatusCreated {
		t.Fatalf("POST status = %d", post.StatusCode)
	}
	putBody := bytes.NewBufferString(` + "`" + `{"titulo":"Go 2","autor":"Ana"}` + "`" + `)
	requisicao, _ := http.NewRequest(http.MethodPut, servidor.URL+"/livros/1", putBody)
	put, err := servidor.Client().Do(requisicao)
	if err != nil {
		t.Fatal(err)
	}
	put.Body.Close()
	if put.StatusCode != http.StatusOK {
		t.Fatalf("PUT status = %d", put.StatusCode)
	}
	get, err := servidor.Client().Get(servidor.URL + "/livros")
	if err != nil {
		t.Fatal(err)
	}
	defer get.Body.Close()
	var livros []Livro
	if err := json.NewDecoder(get.Body).Decode(&livros); err != nil || len(livros) != 1 || livros[0].Titulo != "Go 2" {
		t.Fatalf("livros = %#v, err=%v", livros, err)
	}
	deleteRequest, _ := http.NewRequest(http.MethodDelete, servidor.URL+"/livros/1", nil)
	deleteResponse, err := servidor.Client().Do(deleteRequest)
	if err != nil {
		t.Fatal(err)
	}
	deleteResponse.Body.Close()
	if deleteResponse.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE status = %d", deleteResponse.StatusCode)
	}
}
`),
		},
		{
			Path:        "nivel_5_producao/ex90_hash_senha",
			Title:       "Exercício 90 — Hash de senha",
			Description: "Gere e valide um hash SHA-256 para uma senha; em produção, use KDF apropriado.",
			Response: code(`package main

import (
	"crypto/sha256"
	"encoding/hex"
)

func HashSenha(senha string) string {
	digest := sha256.Sum256([]byte(senha))
	return hex.EncodeToString(digest[:])
}

func ValidarSenha(senha, hash string) bool {
	return HashSenha(senha) == hash
}
`),
			Tests: code(`package main

import "testing"

func TestSenha(t *testing.T) {
	hash := HashSenha("segredo")
	if hash == "segredo" || !ValidarSenha("segredo", hash) {
		t.Fatal("a senha correta deveria validar contra o hash")
	}
	if ValidarSenha("errada", hash) {
		t.Fatal("senha errada não deveria validar")
	}
}
`),
		},
		{
			Path:        "nivel_5_producao/ex91_validador_token",
			Title:       "Exercício 91 — Validador de token",
			Description: "Valide o token esperado no cabeçalho Authorization usando o esquema Bearer.",
			Response: code(`package main

import "net/http"

func ValidarToken(r *http.Request, esperado string) bool {
	return esperado != "" && r.Header.Get("Authorization") == "Bearer "+esperado
}

func MiddlewareToken(proximo http.Handler, esperado string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !ValidarToken(r, esperado) {
			http.Error(w, "não autorizado", http.StatusUnauthorized)
			return
		}
		proximo.ServeHTTP(w, r)
	})
}
`),
			Tests: code(`package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestValidarToken(t *testing.T) {
	requisicao := httptest.NewRequest("GET", "/", nil)
	requisicao.Header.Set("Authorization", "Bearer abc")
	if !ValidarToken(requisicao, "abc") {
		t.Fatal("token válido deveria ser aceito")
	}
	requisicao.Header.Set("Authorization", "Basic abc")
	if ValidarToken(requisicao, "abc") {
		t.Fatal("esquema diferente deveria ser rejeitado")
	}
	proximo := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	resposta := httptest.NewRecorder()
	MiddlewareToken(proximo, "abc").ServeHTTP(resposta, httptest.NewRequest("GET", "/", nil))
	if resposta.Code != http.StatusUnauthorized {
		t.Fatalf("status sem token = %d", resposta.Code)
	}
}
`),
		},
		{
			Path:        "nivel_5_producao/ex92_leitor_csv",
			Title:       "Exercício 92 — Leitor CSV",
			Description: "Importe um CSV com cabeçalho nome,idade para um slice de structs Registro.",
			Response: code(`package main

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
`),
			Tests: code(`package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLerCSV(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "pessoas.csv")
	conteudo := "nome,idade\nAna,20\nBia,30\n"
	if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
	registros, err := LerCSV(caminho)
	if err != nil || len(registros) != 2 || registros[1].Nome != "Bia" || registros[1].Idade != 30 {
		t.Fatalf("registros = %#v, err=%v", registros, err)
	}
}
`),
		},
		{
			Path:        "nivel_5_producao/ex93_escritor_csv",
			Title:       "Exercício 93 — Escritor CSV",
			Description: "Exporte um slice de Relatorio para um arquivo CSV com cabeçalho.",
			Response: code(`package main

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
`),
			Tests: code(`package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEscreverCSV(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "relatorio.csv")
	if err := EscreverCSV(caminho, []Relatorio{{Nome: "Ana", Valor: 10.5}}); err != nil {
		t.Fatal(err)
	}
	conteudo, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	if string(conteudo) != "nome,valor\nAna,10.5\n" {
		t.Fatalf("CSV = %q", conteudo)
	}
}
`),
		},
		{
			Path:        "nivel_5_producao/ex94_base64",
			Title:       "Exercício 94 — Base64",
			Description: "Codifique e decodifique strings usando Base64.",
			Response: code(`package main

import "encoding/base64"

func CodificarBase64(texto string) string {
	return base64.StdEncoding.EncodeToString([]byte(texto))
}

func DecodificarBase64(texto string) (string, error) {
	dados, err := base64.StdEncoding.DecodeString(texto)
	return string(dados), err
}
`),
			Tests: code(`package main

import "testing"

func TestBase64(t *testing.T) {
	codificado := CodificarBase64("Go")
	if codificado != "R28=" {
		t.Fatalf("codificado = %q", codificado)
	}
	if got, err := DecodificarBase64(codificado); err != nil || got != "Go" {
		t.Fatalf("decodificado = %q, %v", got, err)
	}
	if _, err := DecodificarBase64("!"); err == nil {
		t.Fatal("base64 inválido deveria falhar")
	}
}
`),
		},
		{
			Path:        "nivel_5_producao/ex95_env_vars",
			Title:       "Exercício 95 — Variáveis de ambiente",
			Description: "Leia uma variável de ambiente com os.Getenv e use um valor padrão quando estiver vazia.",
			Response: code(`package main

import "os"

func LerEnv(nome, padrao string) string {
	valor := os.Getenv(nome)
	if valor == "" {
		return padrao
	}
	return valor
}
`),
			Tests: code(`package main

import "testing"

func TestLerEnv(t *testing.T) {
	t.Setenv("DESAFIO_GO", "ativo")
	if got := LerEnv("DESAFIO_GO", "inativo"); got != "ativo" {
		t.Fatalf("valor = %q", got)
	}
	if got := LerEnv("DESAFIO_GO_AUSENTE", "padrão"); got != "padrão" {
		t.Fatalf("padrão = %q", got)
	}
}
`),
		},
		{
			Path:        "nivel_5_producao/ex96_rate_limiter",
			Title:       "Exercício 96 — Rate limiter",
			Description: "Permita no máximo N requisições em uma janela simples de um segundo.",
			Response: code(`package main

import (
	"sync"
	"time"
)

type RateLimiter struct {
	mu       sync.Mutex
	limite   int
	inicio   time.Time
	contagem int
}

func NovoRateLimiter(limite int) *RateLimiter {
	return &RateLimiter{limite: limite, inicio: time.Now()}
}

func (r *RateLimiter) Permitir() bool {
	if r == nil || r.limite <= 0 {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	agora := time.Now()
	if agora.Sub(r.inicio) >= time.Second {
		r.inicio = agora
		r.contagem = 0
	}
	if r.contagem >= r.limite {
		return false
	}
	r.contagem++
	return true
}
`),
			Tests: code(`package main

import "testing"

func TestRateLimiter(t *testing.T) {
	limitador := NovoRateLimiter(2)
	if !limitador.Permitir() || !limitador.Permitir() {
		t.Fatal("as duas primeiras requisições deveriam ser permitidas")
	}
	if limitador.Permitir() {
		t.Fatal("a terceira requisição deveria ser limitada")
	}
}
`),
		},
		{
			Path:        "nivel_5_producao/ex97_simulador_migrations",
			Title:       "Exercício 97 — Simulador de migrations",
			Description: "Execute migrations em sequência e pare na primeira que retornar erro.",
			Response: code(`package main

type Migration func() error

func ExecutarMigrations(migrations []Migration) error {
	for _, migration := range migrations {
		if err := migration(); err != nil {
			return err
		}
	}
	return nil
}
`),
			Tests: code(`package main

import (
	"errors"
	"reflect"
	"testing"
)

func TestExecutarMigrations(t *testing.T) {
	var ordem []int
	errEsperado := errors.New("falha")
	err := ExecutarMigrations([]Migration{
		func() error { ordem = append(ordem, 1); return nil },
		func() error { ordem = append(ordem, 2); return errEsperado },
		func() error { ordem = append(ordem, 3); return nil },
	})
	if !errors.Is(err, errEsperado) || !reflect.DeepEqual(ordem, []int{1, 2}) {
		t.Fatalf("err=%v ordem=%v", err, ordem)
	}
}
`),
		},
		{
			Path:        "nivel_5_producao/ex98_log_rotativo",
			Title:       "Exercício 98 — Log rotativo",
			Description: "Grave cada mensagem no arquivo correspondente à data, alternando o arquivo diariamente.",
			Response: code(`package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func GravarLogPorData(diretorio string, data time.Time, mensagem string) (string, error) {
	if err := os.MkdirAll(diretorio, 0o755); err != nil {
		return "", err
	}
	caminho := filepath.Join(diretorio, data.Format("2006-01-02")+".log")
	arquivo, err := os.OpenFile(caminho, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return "", err
	}
	defer arquivo.Close()
	if _, err := fmt.Fprintf(arquivo, "%s %s\n", data.Format("15:04:05"), mensagem); err != nil {
		return "", err
	}
	return caminho, nil
}
`),
			Tests: code(`package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestGravarLogPorData(t *testing.T) {
	diretorio := t.TempDir()
	primeiro, err := GravarLogPorData(diretorio, time.Date(2026, 8, 26, 10, 0, 0, 0, time.UTC), "início")
	if err != nil {
		t.Fatal(err)
	}
	segundo, err := GravarLogPorData(diretorio, time.Date(2026, 8, 27, 10, 0, 0, 0, time.UTC), "continuação")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(primeiro) == filepath.Base(segundo) {
		t.Fatal("datas diferentes deveriam usar arquivos diferentes")
	}
	conteudo, _ := os.ReadFile(primeiro)
	if !strings.Contains(string(conteudo), "início") {
		t.Fatalf("conteúdo = %q", conteudo)
	}
}
`),
		},
		{
			Path:        "nivel_5_producao/ex99_client_http_timeout",
			Title:       "Exercício 99 — Timeout de client HTTP",
			Description: "Crie um client HTTP configurado com timeout de 500 milissegundos.",
			Response: code(`package main

import (
	"net/http"
	"time"
)

func NovoClienteHTTP() *http.Client {
	return &http.Client{Timeout: 500 * time.Millisecond}
}
`),
			Tests: code(`package main

import (
	"testing"
	"time"
)

func TestNovoClienteHTTP(t *testing.T) {
	if got := NovoClienteHTTP().Timeout; got != 500*time.Millisecond {
		t.Fatalf("timeout = %v, want 500ms", got)
	}
}
`),
		},
		{
			Path:        "nivel_5_producao/ex100_arquitetura_limpa",
			Title:       "Exercício 100 — Arquitetura limpa",
			Description: "Una repositório, serviço de domínio e handler HTTP por interfaces, mantendo as camadas desacopladas.",
			Response: code(`package main

import (
	"encoding/json"
	"net/http"
	"sync"
)

type Usuario struct {
	ID   int    ` + "`" + `json:"id"` + "`" + `
	Nome string ` + "`" + `json:"nome"` + "`" + `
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
`),
			Tests: code(`package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestArquiteturaLimpa(t *testing.T) {
	repositorio := NovoMemoriaUsuarioRepository()
	servico := NovoUsuarioService(repositorio)
	servidor := httptest.NewServer(NovoUsuarioHandler(servico))
	defer servidor.Close()
	post, err := servidor.Client().Post(servidor.URL, "application/json", bytes.NewBufferString(` + "`" + `{"nome":"Ana"}` + "`" + `))
	if err != nil {
		t.Fatal(err)
	}
	post.Body.Close()
	if post.StatusCode != http.StatusCreated {
		t.Fatalf("POST status = %d", post.StatusCode)
	}
	get, err := servidor.Client().Get(servidor.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer get.Body.Close()
	var usuarios []Usuario
	if err := json.NewDecoder(get.Body).Decode(&usuarios); err != nil || len(usuarios) != 1 || usuarios[0].ID != 1 {
		t.Fatalf("usuarios = %#v, err=%v", usuarios, err)
	}
}
`),
		},
	}
}
