package main

func nivel3() []Exercise {
	return []Exercise{
		{
			Path:        "nivel_3_avancado/ex41_troca_ponteiro",
			Title:       "Exercício 41 — Troca com ponteiros",
			Description: "Inverta os valores de duas variáveis recebidas por ponteiro.",
			Response: code(`package main

func Trocar(a, b *int) {
	if a == nil || b == nil {
		return
	}
	*a, *b = *b, *a
}
`),
			Tests: code(`package main

import "testing"

func TestTrocar(t *testing.T) {
	a, b := 10, 20
	Trocar(&a, &b)
	if a != 20 || b != 10 {
		t.Fatalf("depois da troca = %d, %d; want 20, 10", a, b)
	}
}
`),
		},
		{
			Path:        "nivel_3_avancado/ex42_interface_geometria",
			Title:       "Exercício 42 — Interface de geometria",
			Description: "Defina Forma com Area e implemente a interface para Quadrado e Circulo.",
			Response: code(`package main

import "math"

type Forma interface {
	Area() float64
}

type Quadrado struct {
	Lado float64
}

func (q Quadrado) Area() float64 {
	return q.Lado * q.Lado
}

type Circulo struct {
	Raio float64
}

func (c Circulo) Area() float64 {
	return math.Pi * c.Raio * c.Raio
}
`),
			Tests: code(`package main

import (
	"math"
	"testing"
)

func TestFormas(t *testing.T) {
	var formas []Forma = []Forma{Quadrado{Lado: 3}, Circulo{Raio: 2}}
	if got := formas[0].Area(); got != 9 {
		t.Errorf("área do quadrado = %v, want 9", got)
	}
	if got := formas[1].Area(); math.Abs(got-4*math.Pi) > 1e-9 {
		t.Errorf("área do círculo = %v, want %v", got, 4*math.Pi)
	}
}
`),
		},
		{
			Path:        "nivel_3_avancado/ex43_conta_bancaria",
			Title:       "Exercício 43 — Conta bancária",
			Description: "Crie uma conta com métodos de ponteiro Depositar e Sacar, validando valores e saldo.",
			Response: code(`package main

import "errors"

type ContaBancaria struct {
	Saldo float64
}

func (c *ContaBancaria) Depositar(valor float64) error {
	if c == nil || valor <= 0 {
		return errors.New("depósito inválido")
	}
	c.Saldo += valor
	return nil
}

func (c *ContaBancaria) Sacar(valor float64) error {
	if c == nil || valor <= 0 {
		return errors.New("saque inválido")
	}
	if valor > c.Saldo {
		return errors.New("saldo insuficiente")
	}
	c.Saldo -= valor
	return nil
}
`),
			Tests: code(`package main

import "testing"

func TestContaBancaria(t *testing.T) {
	conta := &ContaBancaria{}
	if err := conta.Depositar(100); err != nil {
		t.Fatal(err)
	}
	if err := conta.Sacar(40); err != nil {
		t.Fatal(err)
	}
	if conta.Saldo != 60 {
		t.Fatalf("saldo = %v, want 60", conta.Saldo)
	}
	if err := conta.Sacar(61); err == nil {
		t.Fatal("saque acima do saldo deveria falhar")
	}
	if err := conta.Depositar(0); err == nil {
		t.Fatal("depósito zero deveria falhar")
	}
}
`),
		},
		{
			Path:        "nivel_3_avancado/ex44_divisao_zero",
			Title:       "Exercício 44 — Divisão por zero",
			Description: "Retorne um erro customizado quando o denominador for zero.",
			Response: code(`package main

import "errors"

type ErroDivisaoZero struct{}

func (ErroDivisaoZero) Error() string {
	return "divisão por zero"
}

func Dividir(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErroDivisaoZero{}
	}
	return a / b, nil
}

var _ error = ErroDivisaoZero{}
var _ = errors.Is
`),
			Tests: code(`package main

import (
	"errors"
	"testing"
)

func TestDividir(t *testing.T) {
	if got, err := Dividir(8, 2); err != nil || got != 4 {
		t.Fatalf("Dividir(8, 2) = %v, %v; want 4, nil", got, err)
	}
	_, err := Dividir(1, 0)
	var alvo ErroDivisaoZero
	if !errors.As(err, &alvo) {
		t.Fatalf("erro = %v, want ErroDivisaoZero", err)
	}
}
`),
		},
		{
			Path:        "nivel_3_avancado/ex45_gerador_id_closure",
			Title:       "Exercício 45 — Gerador de ID com closure",
			Description: "Crie uma closure que incremente e retorne um ID a cada chamada.",
			Response: code(`package main

func GeradorID(inicial int) func() int {
	proximo := inicial
	return func() int {
		proximo++
		return proximo
	}
}
`),
			Tests: code(`package main

import "testing"

func TestGeradorID(t *testing.T) {
	gerar := GeradorID(10)
	if got := gerar(); got != 11 {
		t.Fatalf("primeiro ID = %d, want 11", got)
	}
	if got := gerar(); got != 12 {
		t.Fatalf("segundo ID = %d, want 12", got)
	}
	outro := GeradorID(0)
	if got := outro(); got != 1 {
		t.Fatalf("closures deveriam manter estados separados; got %d", got)
	}
}
`),
		},
		{
			Path:        "nivel_3_avancado/ex46_interface_db",
			Title:       "Exercício 46 — Interface DB",
			Description: "Defina DB com Salvar e Buscar e implemente uma versão em memória.",
			Response: code(`package main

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
`),
			Tests: code(`package main

import "testing"

func TestMemoriaDB(t *testing.T) {
	var banco DB = NovaMemoriaDB()
	if err := banco.Salvar("nome", "Ana"); err != nil {
		t.Fatal(err)
	}
	if got, err := banco.Buscar("nome"); err != nil || got != "Ana" {
		t.Fatalf("Buscar(nome) = %q, %v; want Ana, nil", got, err)
	}
	if _, err := banco.Buscar("ausente"); err == nil {
		t.Fatal("chave ausente deveria retornar erro")
	}
}
`),
		},
		{
			Path:        "nivel_3_avancado/ex47_modificar_pedido",
			Title:       "Exercício 47 — Modificar pedido",
			Description: "Altere o endereço de entrega de um Pedido usando um ponteiro.",
			Response: code(`package main

type Pedido struct {
	EnderecoEntrega string
}

func AtualizarEndereco(pedido *Pedido, endereco string) {
	if pedido != nil {
		pedido.EnderecoEntrega = endereco
	}
}
`),
			Tests: code(`package main

import "testing"

func TestAtualizarEndereco(t *testing.T) {
	pedido := &Pedido{EnderecoEntrega: "Rua A"}
	AtualizarEndereco(pedido, "Rua B")
	if pedido.EnderecoEntrega != "Rua B" {
		t.Fatalf("endereço = %q, want Rua B", pedido.EnderecoEntrega)
	}
}
`),
		},
		{
			Path:        "nivel_3_avancado/ex48_contador_defer",
			Title:       "Exercício 48 — Contador com defer",
			Description: "Incremente um contador e registre seu valor ao final da função usando defer.",
			Response: code(`package main

func IncrementarComRegistro(contador *int, registro *[]int) {
	if contador == nil || registro == nil {
		return
	}
	defer func() {
		*registro = append(*registro, *contador)
	}()
	(*contador)++
}
`),
			Tests: code(`package main

import "testing"

func TestIncrementarComRegistro(t *testing.T) {
	contador := 4
	var registro []int
	IncrementarComRegistro(&contador, &registro)
	if contador != 5 {
		t.Fatalf("contador = %d, want 5", contador)
	}
	if len(registro) != 1 || registro[0] != 5 {
		t.Fatalf("registro = %v, want [5]", registro)
	}
}
`),
		},
		{
			Path:        "nivel_3_avancado/ex49_fatoracao_ponteiro",
			Title:       "Exercício 49 — Fatoração com ponteiro",
			Description: "Atualize diretamente na memória o valor apontado para seu fatorial.",
			Response: code(`package main

func FatorialNoPonteiro(valor *int) {
	if valor == nil {
		return
	}
	if *valor < 0 {
		*valor = 0
		return
	}
	original := *valor
	resultado := 1
	for i := 2; i <= original; i++ {
		resultado *= i
	}
	*valor = resultado
}
`),
			Tests: code(`package main

import "testing"

func TestFatorialNoPonteiro(t *testing.T) {
	valor := 5
	FatorialNoPonteiro(&valor)
	if valor != 120 {
		t.Fatalf("valor = %d, want 120", valor)
	}
	}
`),
		},
		{
			Path:        "nivel_3_avancado/ex50_validador_customizado",
			Title:       "Exercício 50 — Validador customizado",
			Description: "Crie a interface Validador e um Formulario que valide nome e e-mail.",
			Response: code(`package main

import (
	"errors"
	"strings"
)

type Validador interface {
	Validar() error
}

type Formulario struct {
	Nome  string
	Email string
}

func (f Formulario) Validar() error {
	if strings.TrimSpace(f.Nome) == "" {
		return errors.New("nome obrigatório")
	}
	if !strings.Contains(f.Email, "@") {
		return errors.New("e-mail inválido")
	}
	return nil
}

func ValidarFormulario(v Validador) error {
	if v == nil {
		return errors.New("validador inexistente")
	}
	return v.Validar()
}
`),
			Tests: code(`package main

import "testing"

func TestValidarFormulario(t *testing.T) {
	if err := ValidarFormulario(Formulario{Nome: "Ana", Email: "ana@exemplo.com"}); err != nil {
		t.Fatal(err)
	}
	if err := ValidarFormulario(Formulario{Nome: "", Email: "ana@exemplo.com"}); err == nil {
		t.Fatal("nome vazio deveria falhar")
	}
	if err := ValidarFormulario(Formulario{Nome: "Ana", Email: "ana"}); err == nil {
		t.Fatal("e-mail sem @ deveria falhar")
	}
}
`),
		},
		{
			Path:        "nivel_3_avancado/ex51_parser_int",
			Title:       "Exercício 51 — Parser de inteiro",
			Description: "Encapsule strconv.Atoi e transforme erros em uma mensagem amigável.",
			Response: code(`package main

import (
	"fmt"
	"strconv"
)

func ParseInteiro(texto string) (int, error) {
	valor, err := strconv.Atoi(texto)
	if err != nil {
		return 0, fmt.Errorf("inteiro inválido %q: %w", texto, err)
	}
	return valor, nil
}
`),
			Tests: code(`package main

import "testing"

func TestParseInteiro(t *testing.T) {
	if got, err := ParseInteiro("42"); err != nil || got != 42 {
		t.Fatalf("ParseInteiro(42) = %d, %v", got, err)
	}
	if _, err := ParseInteiro("abc"); err == nil {
		t.Fatal("texto inválido deveria retornar erro")
	}
}
`),
		},
		{
			Path:        "nivel_3_avancado/ex52_lista_encadeada",
			Title:       "Exercício 52 — Lista encadeada",
			Description: "Modele nós ligados por *Node e permita adicionar valores e percorrer a lista.",
			Response: code(`package main

type Node struct {
	Valor    int
	Proximo  *Node
}

type Lista struct {
	Inicio *Node
}

func (l *Lista) Adicionar(valor int) {
	novo := &Node{Valor: valor}
	if l.Inicio == nil {
		l.Inicio = novo
		return
	}
	ultimo := l.Inicio
	for ultimo.Proximo != nil {
		ultimo = ultimo.Proximo
	}
	ultimo.Proximo = novo
}

func (l *Lista) Valores() []int {
	valores := make([]int, 0)
	for atual := l.Inicio; atual != nil; atual = atual.Proximo {
		valores = append(valores, atual.Valor)
	}
	return valores
}
`),
			Tests: code(`package main

import (
	"reflect"
	"testing"
)

func TestLista(t *testing.T) {
	var lista Lista
	lista.Adicionar(1)
	lista.Adicionar(2)
	lista.Adicionar(3)
	if got := lista.Valores(); !reflect.DeepEqual(got, []int{1, 2, 3}) {
		t.Fatalf("Valores() = %v", got)
	}
	if lista.Inicio == nil || lista.Inicio.Proximo == nil {
		t.Fatal("os nós deveriam apontar para o próximo elemento")
	}
}
`),
		},
		{
			Path:        "nivel_3_avancado/ex53_ponteiro_slice",
			Title:       "Exercício 53 — Ponteiro para slice",
			Description: "Modifique o tamanho de um slice recebendo um ponteiro para ele; novos itens devem ser zero.",
			Response: code(`package main

func RedimensionarSlice(valores *[]int, tamanho int) {
	if valores == nil {
		return
	}
	if tamanho < 0 {
		tamanho = 0
	}
	if tamanho <= len(*valores) {
		*valores = (*valores)[:tamanho]
		return
	}
	*valores = append(*valores, make([]int, tamanho-len(*valores))...)
}
`),
			Tests: code(`package main

import (
	"reflect"
	"testing"
)

func TestRedimensionarSlice(t *testing.T) {
	valores := []int{1, 2, 3}
	RedimensionarSlice(&valores, 5)
	if !reflect.DeepEqual(valores, []int{1, 2, 3, 0, 0}) {
		t.Fatalf("aumentado = %v", valores)
	}
	RedimensionarSlice(&valores, 2)
	if !reflect.DeepEqual(valores, []int{1, 2}) {
		t.Fatalf("reduzido = %v", valores)
	}
}
`),
		},
		{
			Path:        "nivel_3_avancado/ex54_notificador",
			Title:       "Exercício 54 — Notificador",
			Description: "Envie notificações SMS e Email por meio de uma interface e polimorfismo.",
			Response: code(`package main

import "fmt"

type Notificador interface {
	Enviar(mensagem string) string
}

type SMS struct {
	Numero string
}

func (s SMS) Enviar(mensagem string) string {
	return fmt.Sprintf("SMS para %s: %s", s.Numero, mensagem)
}

type Email struct {
	Endereco string
}

func (e Email) Enviar(mensagem string) string {
	return fmt.Sprintf("Email para %s: %s", e.Endereco, mensagem)
}

func EnviarNotificacao(notificador Notificador, mensagem string) string {
	if notificador == nil {
		return ""
	}
	return notificador.Enviar(mensagem)
}
`),
			Tests: code(`package main

import "testing"

func TestEnviarNotificacao(t *testing.T) {
	if got := EnviarNotificacao(SMS{Numero: "9999"}, "Olá"); got != "SMS para 9999: Olá" {
		t.Fatalf("SMS = %q", got)
	}
	if got := EnviarNotificacao(Email{Endereco: "ana@exemplo.com"}, "Olá"); got != "Email para ana@exemplo.com: Olá" {
		t.Fatalf("Email = %q", got)
	}
}
`),
		},
		{
			Path:        "nivel_3_avancado/ex55_calculadora_closures",
			Title:       "Exercício 55 — Calculadora com closures",
			Description: "Crie uma fábrica de funções matemáticas para os operadores básicos.",
			Response: code(`package main

import "errors"

func CriarOperacao(operador rune) (func(float64, float64) float64, error) {
	switch operador {
	case '+':
		return func(a, b float64) float64 { return a + b }, nil
	case '-':
		return func(a, b float64) float64 { return a - b }, nil
	case '*':
		return func(a, b float64) float64 { return a * b }, nil
	case '/':
		return func(a, b float64) float64 {
			if b == 0 {
				return 0
			}
			return a / b
		}, nil
	default:
		return nil, errors.New("operador inválido")
	}
}
`),
			Tests: code(`package main

import "testing"

func TestCriarOperacao(t *testing.T) {
	operacao, err := CriarOperacao('*')
	if err != nil || operacao(4, 5) != 20 {
		t.Fatalf("operação = %v, %v; want 20, nil", operacao(4, 5), err)
	}
	if _, err := CriarOperacao('%'); err == nil {
		t.Fatal("operador desconhecido deveria falhar")
	}
}
`),
		},
		{
			Path:        "nivel_3_avancado/ex56_erro_timeout",
			Title:       "Exercício 56 — Erro de timeout",
			Description: "Simule uma operação e retorne o erro customizado Prazo Excedido quando a duração ultrapassar o prazo.",
			Response: code(`package main

import "time"

type ErroPrazoExcedido struct{}

func (ErroPrazoExcedido) Error() string {
	return "Prazo Excedido"
}

func ExecutarComPrazo(duracao, prazo time.Duration) error {
	if duracao > prazo {
		return ErroPrazoExcedido{}
	}
	return nil
}
`),
			Tests: code(`package main

import (
	"errors"
	"testing"
	"time"
)

func TestExecutarComPrazo(t *testing.T) {
	if err := ExecutarComPrazo(10*time.Millisecond, 20*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	err := ExecutarComPrazo(30*time.Millisecond, 20*time.Millisecond)
	var alvo ErroPrazoExcedido
	if !errors.As(err, &alvo) || err.Error() != "Prazo Excedido" {
		t.Fatalf("erro = %v, want ErroPrazoExcedido", err)
	}
}
`),
		},
		{
			Path:        "nivel_3_avancado/ex57_stack",
			Title:       "Exercício 57 — Stack",
			Description: "Crie uma pilha com Push e Pop; Pop em pilha vazia deve retornar erro.",
			Response: code(`package main

import "errors"

type Stack struct {
	valores []int
}

func NovaStack() *Stack {
	return &Stack{}
}

func (s *Stack) Push(valor int) {
	s.valores = append(s.valores, valor)
}

func (s *Stack) Pop() (int, error) {
	if len(s.valores) == 0 {
		return 0, errors.New("pilha vazia")
	}
	ultimo := len(s.valores) - 1
	valor := s.valores[ultimo]
	s.valores = s.valores[:ultimo]
	return valor, nil
}

func (s *Stack) Len() int {
	return len(s.valores)
}
`),
			Tests: code(`package main

import "testing"

func TestStack(t *testing.T) {
	stack := NovaStack()
	stack.Push(1)
	stack.Push(2)
	if got, _ := stack.Pop(); got != 2 {
		t.Fatalf("Pop() = %d, want 2", got)
	}
	if got, _ := stack.Pop(); got != 1 {
		t.Fatalf("Pop() = %d, want 1", got)
	}
	if _, err := stack.Pop(); err == nil {
		t.Fatal("Pop em pilha vazia deveria falhar")
	}
}
`),
		},
		{
			Path:        "nivel_3_avancado/ex58_queue",
			Title:       "Exercício 58 — Queue",
			Description: "Crie uma fila com Enqueue e Dequeue em ordem FIFO.",
			Response: code(`package main

import "errors"

type Queue struct {
	valores []int
}

func NovaQueue() *Queue {
	return &Queue{}
}

func (q *Queue) Enqueue(valor int) {
	q.valores = append(q.valores, valor)
}

func (q *Queue) Dequeue() (int, error) {
	if len(q.valores) == 0 {
		return 0, errors.New("fila vazia")
	}
	valor := q.valores[0]
	q.valores = q.valores[1:]
	return valor, nil
}

func (q *Queue) Len() int {
	return len(q.valores)
}
`),
			Tests: code(`package main

import "testing"

func TestQueue(t *testing.T) {
	fila := NovaQueue()
	fila.Enqueue(1)
	fila.Enqueue(2)
	if got, _ := fila.Dequeue(); got != 1 {
		t.Fatalf("Dequeue() = %d, want 1", got)
	}
	if got, _ := fila.Dequeue(); got != 2 {
		t.Fatalf("Dequeue() = %d, want 2", got)
	}
	if _, err := fila.Dequeue(); err == nil {
		t.Fatal("Dequeue em fila vazia deveria falhar")
	}
}
`),
		},
		{
			Path:        "nivel_3_avancado/ex59_dicionario_busca",
			Title:       "Exercício 59 — Busca em dicionário",
			Description: "Defina uma interface de dicionário e retorne erro quando a palavra não existir.",
			Response: code(`package main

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
`),
			Tests: code(`package main

import "testing"

func TestDicionario(t *testing.T) {
	dicionario := NovoDicionario(map[string]string{"go": "linguagem"})
	if got, err := dicionario.Buscar("go"); err != nil || got != "linguagem" {
		t.Fatalf("Buscar(go) = %q, %v", got, err)
	}
	if _, err := dicionario.Buscar("rust"); err == nil {
		t.Fatal("palavra ausente deveria retornar erro")
	}
}
`),
		},
		{
			Path:        "nivel_3_avancado/ex60_filtro_dinamico",
			Title:       "Exercício 60 — Filtro dinâmico",
			Description: "Processe um slice com uma função callback que decide quais valores permanecem.",
			Response: code(`package main

func FiltrarDinamico(valores []int, filtro func(int) bool) []int {
	resultado := make([]int, 0)
	for _, valor := range valores {
		if filtro != nil && filtro(valor) {
			resultado = append(resultado, valor)
		}
	}
	return resultado
}
`),
			Tests: code(`package main

import (
	"reflect"
	"testing"
)

func TestFiltrarDinamico(t *testing.T) {
	got := FiltrarDinamico([]int{1, 2, 3, 4}, func(valor int) bool { return valor > 2 })
	if want := []int{3, 4}; !reflect.DeepEqual(got, want) {
		t.Fatalf("FiltrarDinamico() = %v, want %v", got, want)
	}
}
`),
		},
	}
}
