package main

func nivel4() []Exercise {
	return []Exercise{
		{
			Path:        "nivel_4_concorrencia/ex61_goroutine_simples",
			Title:       "Exercício 61 — Goroutine simples",
			Description: "Execute incrementos em goroutines e proteja a escrita compartilhada.",
			Response: code(`package main

import "sync"

func IncrementarConcorrente(repeticoes int) int {
	if repeticoes <= 0 {
		return 0
	}
	var mu sync.Mutex
	var total int
	var wg sync.WaitGroup
	for i := 0; i < repeticoes; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			total++
			mu.Unlock()
		}()
	}
	wg.Wait()
	return total
}
`),
			Tests: code(`package main

import "testing"

func TestIncrementarConcorrente(t *testing.T) {
	if got := IncrementarConcorrente(1000); got != 1000 {
		t.Fatalf("IncrementarConcorrente(1000) = %d, want 1000", got)
	}
}
`),
		},
		{
			Path:        "nivel_4_concorrencia/ex62_canal_comunicacao",
			Title:       "Exercício 62 — Canal de comunicação",
			Description: "Envie uma mensagem de uma goroutine para a função chamadora por meio de um channel.",
			Response: code(`package main

func EnviarMensagem(mensagem string) <-chan string {
	canal := make(chan string, 1)
	go func() {
		defer close(canal)
		canal <- mensagem
	}()
	return canal
}
`),
			Tests: code(`package main

import "testing"

func TestEnviarMensagem(t *testing.T) {
	if got := <-EnviarMensagem("olá pelo canal"); got != "olá pelo canal" {
		t.Fatalf("mensagem = %q", got)
	}
}
`),
		},
		{
			Path:        "nivel_4_concorrencia/ex63_soma_concorrente",
			Title:       "Exercício 63 — Soma concorrente",
			Description: "Divida um slice em duas partes, some cada parte em uma goroutine e combine os resultados.",
			Response: code(`package main

import "sync"

func SomaEmDuasGoroutines(valores []int) int {
	meio := len(valores) / 2
	resultados := make(chan int, 2)
	var wg sync.WaitGroup
	somar := func(parte []int) {
		defer wg.Done()
		soma := 0
		for _, valor := range parte {
			soma += valor
		}
		resultados <- soma
	}
	wg.Add(2)
	go somar(valores[:meio])
	go somar(valores[meio:])
	wg.Wait()
	close(resultados)
	soma := 0
	for valor := range resultados {
		soma += valor
	}
	return soma
}
`),
			Tests: code(`package main

import "testing"

func TestSomaEmDuasGoroutines(t *testing.T) {
	if got := SomaEmDuasGoroutines([]int{1, 2, 3, 4, 5}); got != 15 {
		t.Fatalf("soma = %d, want 15", got)
	}
	if got := SomaEmDuasGoroutines(nil); got != 0 {
		t.Fatalf("soma vazia = %d, want 0", got)
	}
}
`),
		},
		{
			Path:        "nivel_4_concorrencia/ex64_canal_buffer",
			Title:       "Exercício 64 — Canal com buffer",
			Description: "Processe uma fila de tarefas usando um canal com buffer; cada tarefa deve ser dobrada.",
			Response: code(`package main

func ProcessarFila(tarefas []int) []int {
	fila := make(chan int, len(tarefas))
	for _, tarefa := range tarefas {
		fila <- tarefa
	}
	close(fila)
	resultado := make([]int, 0, len(tarefas))
	for tarefa := range fila {
		resultado = append(resultado, tarefa*2)
	}
	return resultado
}
`),
			Tests: code(`package main

import (
	"reflect"
	"testing"
)

func TestProcessarFila(t *testing.T) {
	got := ProcessarFila([]int{1, 2, 3})
	if want := []int{2, 4, 6}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ProcessarFila() = %v, want %v", got, want)
	}
}
`),
		},
		{
			Path:        "nivel_4_concorrencia/ex65_worker_pool",
			Title:       "Exercício 65 — Worker pool",
			Description: "Crie workers concorrentes que leiam jobs de um canal e retornem cada valor dobrado na ordem original.",
			Response: code(`package main

import "sync"

func WorkerPool(jobs []int, quantidade int) []int {
	if quantidade < 1 {
		quantidade = 1
	}
	resultados := make([]int, len(jobs))
	type poolJob struct {
		indice int
		valor  int
	}
	canal := make(chan poolJob)
	var wg sync.WaitGroup
	for i := 0; i < quantidade; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range canal {
				resultados[job.indice] = job.valor * 2
			}
		}()
	}
	go func() {
		for indice, valor := range jobs {
			canal <- poolJob{indice: indice, valor: valor}
		}
		close(canal)
	}()
	wg.Wait()
	return resultados
}
`),
			Tests: code(`package main

import (
	"reflect"
	"testing"
)

func TestWorkerPool(t *testing.T) {
	got := WorkerPool([]int{1, 2, 3, 4, 5}, 3)
	if want := []int{2, 4, 6, 8, 10}; !reflect.DeepEqual(got, want) {
		t.Fatalf("WorkerPool() = %v, want %v", got, want)
	}
}
`),
		},
		{
			Path:        "nivel_4_concorrencia/ex66_mutex",
			Title:       "Exercício 66 — Mutex",
			Description: "Resolva a condição de corrida protegendo incrementos compartilhados com sync.Mutex.",
			Response: code(`package main

import "sync"

func IncrementarComMutex(repeticoes, quantidade int) int {
	if repeticoes <= 0 || quantidade <= 0 {
		return 0
	}
	var mu sync.Mutex
	var total int
	var wg sync.WaitGroup
	for i := 0; i < quantidade; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < repeticoes; j++ {
				mu.Lock()
				total++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return total
}
`),
			Tests: code(`package main

import "testing"

func TestIncrementarComMutex(t *testing.T) {
	if got := IncrementarComMutex(100, 4); got != 400 {
		t.Fatalf("total = %d, want 400", got)
	}
}
`),
		},
		{
			Path:        "nivel_4_concorrencia/ex67_contador_atomico",
			Title:       "Exercício 67 — Contador atômico",
			Description: "Implemente um contador usando operações de sync/atomic.",
			Response: code(`package main

import "sync/atomic"

type ContadorAtomico struct {
	valor int64
}

func (c *ContadorAtomico) Incrementar() {
	atomic.AddInt64(&c.valor, 1)
}

func (c *ContadorAtomico) Valor() int64 {
	return atomic.LoadInt64(&c.valor)
}
`),
			Tests: code(`package main

import (
	"sync"
	"testing"
)

func TestContadorAtomico(t *testing.T) {
	var contador ContadorAtomico
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			contador.Incrementar()
		}()
	}
	wg.Wait()
	if got := contador.Valor(); got != 100 {
		t.Fatalf("Valor() = %d, want 100", got)
	}
}
`),
		},
		{
			Path:        "nivel_4_concorrencia/ex68_select_multiplexador",
			Title:       "Exercício 68 — Select multiplexador",
			Description: "Leia dois canais diferentes com select até que ambos sejam encerrados.",
			Response: code(`package main

func Multiplexar(primeiro, segundo <-chan string) []string {
	resultado := make([]string, 0)
	for primeiro != nil || segundo != nil {
		select {
		case valor, ok := <-primeiro:
			if !ok {
				primeiro = nil
				continue
			}
			resultado = append(resultado, valor)
		case valor, ok := <-segundo:
			if !ok {
				segundo = nil
				continue
			}
			resultado = append(resultado, valor)
		}
	}
	return resultado
}
`),
			Tests: code(`package main

import (
	"sort"
	"testing"
)

func TestMultiplexar(t *testing.T) {
	primeiro := make(chan string, 2)
	segundo := make(chan string, 2)
	primeiro <- "a"
	primeiro <- "b"
	segundo <- "c"
	segundo <- "d"
	close(primeiro)
	close(segundo)
	got := Multiplexar(primeiro, segundo)
	sort.Strings(got)
	want := []string{"a", "b", "c", "d"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Multiplexar() = %v, want %v", got, want)
		}
	}
}
`),
		},
		{
			Path:        "nivel_4_concorrencia/ex69_canal_encerra",
			Title:       "Exercício 69 — Canal de encerramento",
			Description: "Interrompa um loop concorrente quando receber um sinal em um canal.",
			Response: code(`package main

func ExecutarAteSinal(parar <-chan struct{}) <-chan int {
	valores := make(chan int)
	go func() {
		defer close(valores)
		for numero := 0; ; numero++ {
			select {
			case <-parar:
				return
			case valores <- numero:
			}
		}
	}()
	return valores
}
`),
			Tests: code(`package main

import (
	"testing"
	"time"
)

func TestExecutarAteSinal(t *testing.T) {
	parar := make(chan struct{})
	valores := ExecutarAteSinal(parar)
	select {
	case <-valores:
	case <-time.After(time.Second):
		t.Fatal("a goroutine não produziu valor")
	}
	close(parar)
	select {
	case _, ok := <-valores:
		for ok {
			_, ok = <-valores
		}
	case <-time.After(time.Second):
		t.Fatal("o canal não foi encerrado após o sinal")
	}
}
`),
		},
		{
			Path:        "nivel_4_concorrencia/ex70_producer_consumer",
			Title:       "Exercício 70 — Producer/consumer",
			Description: "Crie uma goroutine produtora e uma consumidora que preservem a sequência dos números.",
			Response: code(`package main

func ProduzirEConsumir(valores []int) []int {
	producao := make(chan int)
	consumo := make(chan int)
	go func() {
		defer close(producao)
		for _, valor := range valores {
			producao <- valor
		}
	}()
	go func() {
		defer close(consumo)
		for valor := range producao {
			consumo <- valor
		}
	}()
	resultado := make([]int, 0, len(valores))
	for valor := range consumo {
		resultado = append(resultado, valor)
	}
	return resultado
}
`),
			Tests: code(`package main

import (
	"reflect"
	"testing"
)

func TestProduzirEConsumir(t *testing.T) {
	got := ProduzirEConsumir([]int{1, 2, 3})
	if want := []int{1, 2, 3}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ProduzirEConsumir() = %v, want %v", got, want)
	}
}
`),
		},
		{
			Path:        "nivel_4_concorrencia/ex71_timeout_select",
			Title:       "Exercício 71 — Timeout com select",
			Description: "Cancele a espera por uma mensagem usando time.After quando o prazo terminar.",
			Response: code(`package main

import (
	"errors"
	"time"
)

func AguardarComTimeout(canal <-chan string, timeout time.Duration) (string, error) {
	select {
	case valor, ok := <-canal:
		if !ok {
			return "", errors.New("canal fechado")
		}
		return valor, nil
	case <-time.After(timeout):
		return "", errors.New("timeout")
	}
}
`),
			Tests: code(`package main

import (
	"testing"
	"time"
)

func TestAguardarComTimeout(t *testing.T) {
	canal := make(chan string, 1)
	canal <- "ok"
	if got, err := AguardarComTimeout(canal, time.Second); err != nil || got != "ok" {
		t.Fatalf("resultado = %q, %v", got, err)
	}
	if _, err := AguardarComTimeout(make(chan string), 2*time.Millisecond); err == nil {
		t.Fatal("espera deveria expirar")
	}
}
`),
		},
		{
			Path:        "nivel_4_concorrencia/ex72_sync_once",
			Title:       "Exercício 72 — sync.Once",
			Description: "Garanta que uma inicialização aconteça uma única vez mesmo com chamadas concorrentes.",
			Response: code(`package main

import "sync"

type Inicializador struct {
	once               sync.Once
	ValorInicializado  int
}

func (i *Inicializador) Inicializar(fn func() int) {
	if i == nil || fn == nil {
		return
	}
	i.once.Do(func() {
		i.ValorInicializado = fn()
	})
}
`),
			Tests: code(`package main

import (
	"sync"
	"testing"
)

func TestInicializador(t *testing.T) {
	var inicializador Inicializador
	chamadas := 0
	var mu sync.Mutex
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			inicializador.Inicializar(func() int {
				mu.Lock()
				defer mu.Unlock()
				chamadas++
				return 42
			})
		}()
	}
	wg.Wait()
	if inicializador.ValorInicializado != 42 || chamadas != 1 {
		t.Fatalf("valor=%d chamadas=%d, want 42 e 1", inicializador.ValorInicializado, chamadas)
	}
}
`),
		},
		{
			Path:        "nivel_4_concorrencia/ex73_pipeline_dados",
			Title:       "Exercício 73 — Pipeline de dados",
			Description: "Monte três estágios de canais: gerar valores, dobrar valores e coletar a saída.",
			Response: code(`package main

func Pipeline(valores []int) []int {
	gerados := make(chan int)
	dobrados := make(chan int)
	go func() {
		defer close(gerados)
		for _, valor := range valores {
			gerados <- valor
		}
	}()
	go func() {
		defer close(dobrados)
		for valor := range gerados {
			dobrados <- valor * 2
		}
	}()
	resultado := make([]int, 0, len(valores))
	for valor := range dobrados {
		resultado = append(resultado, valor)
	}
	return resultado
}
`),
			Tests: code(`package main

import (
	"reflect"
	"testing"
)

func TestPipeline(t *testing.T) {
	got := Pipeline([]int{1, 2, 3})
	if want := []int{2, 4, 6}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Pipeline() = %v, want %v", got, want)
	}
}
`),
		},
		{
			Path:        "nivel_4_concorrencia/ex74_fan_in",
			Title:       "Exercício 74 — Fan-in",
			Description: "Combine múltiplos canais de entrada em um canal central e feche a saída ao final.",
			Response: code(`package main

import "sync"

func FanIn(canais ...<-chan int) <-chan int {
	saida := make(chan int)
	var wg sync.WaitGroup
	for _, canal := range canais {
		wg.Add(1)
		go func(entrada <-chan int) {
			defer wg.Done()
			for valor := range entrada {
				saida <- valor
			}
		}(canal)
	}
	go func() {
		wg.Wait()
		close(saida)
	}()
	return saida
}
`),
			Tests: code(`package main

import (
	"sort"
	"testing"
	)

func TestFanIn(t *testing.T) {
	a := make(chan int, 2)
	b := make(chan int, 2)
	a <- 1
	a <- 2
	b <- 3
	b <- 4
	close(a)
	close(b)
	var got []int
	for valor := range FanIn(a, b) {
		got = append(got, valor)
	}
	sort.Ints(got)
	want := []int{1, 2, 3, 4}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("FanIn() = %v, want %v", got, want)
		}
	}
}
`),
		},
		{
			Path:        "nivel_4_concorrencia/ex75_fan_out",
			Title:       "Exercício 75 — Fan-out",
			Description: "Distribua tarefas para múltiplos workers e devolva os resultados na ordem de entrada.",
			Response: code(`package main

import "sync"

func FanOut(tarefas []int, quantidade int) []int {
	if quantidade < 1 {
		quantidade = 1
	}
	resultados := make([]int, len(tarefas))
	type fanOutTask struct {
		indice int
		valor  int
	}
	canal := make(chan fanOutTask)
	var wg sync.WaitGroup
	for i := 0; i < quantidade; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for tarefa := range canal {
				resultados[tarefa.indice] = tarefa.valor * 2
			}
		}()
	}
	go func() {
		for indice, valor := range tarefas {
			canal <- fanOutTask{indice: indice, valor: valor}
		}
		close(canal)
	}()
	wg.Wait()
	return resultados
}
`),
			Tests: code(`package main

import (
	"reflect"
	"testing"
)

func TestFanOut(t *testing.T) {
	got := FanOut([]int{1, 2, 3, 4}, 2)
	if want := []int{2, 4, 6, 8}; !reflect.DeepEqual(got, want) {
		t.Fatalf("FanOut() = %v, want %v", got, want)
	}
}
`),
		},
		{
			Path:        "nivel_4_concorrencia/ex76_verificador_links",
			Title:       "Exercício 76 — Verificador de links",
			Description: "Consulte status HTTP de vários links concorrentemente e retorne 0 para falhas de rede.",
			Response: code(`package main

import (
	"io"
	"net/http"
	"sync"
)

func VerificarLinks(urls []string, client *http.Client) map[string]int {
	if client == nil {
		client = http.DefaultClient
	}
	resultado := make(map[string]int, len(urls))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, url := range urls {
		url := url
		wg.Add(1)
		go func() {
			defer wg.Done()
			status := 0
			resposta, err := client.Get(url)
			if err == nil {
				status = resposta.StatusCode
				_, _ = io.Copy(io.Discard, resposta.Body)
				resposta.Body.Close()
			}
			mu.Lock()
			resultado[url] = status
			mu.Unlock()
		}()
	}
	wg.Wait()
	return resultado
}
`),
			Tests: code(`package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVerificarLinks(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/ok" {
			w.WriteHeader(http.StatusOK)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer servidor.Close()
	got := VerificarLinks([]string{servidor.URL + "/ok", servidor.URL + "/missing"}, servidor.Client())
	if got[servidor.URL+"/ok"] != http.StatusOK || got[servidor.URL+"/missing"] != http.StatusNotFound {
		t.Fatalf("status = %#v", got)
	}
}
`),
		},
		{
			Path:        "nivel_4_concorrencia/ex77_map_concorrente",
			Title:       "Exercício 77 — Map concorrente",
			Description: "Proteja leitura e escrita de um map com sync.RWMutex.",
			Response: code(`package main

import "sync"

type MapaSeguro struct {
	mu    sync.RWMutex
	dados map[string]int
}

func NovoMapaSeguro() *MapaSeguro {
	return &MapaSeguro{dados: make(map[string]int)}
}

func (m *MapaSeguro) Definir(chave string, valor int) {
	m.mu.Lock()
	m.dados[chave] = valor
	m.mu.Unlock()
}

func (m *MapaSeguro) Obter(chave string) (int, bool) {
	m.mu.RLock()
	valor, existe := m.dados[chave]
	m.mu.RUnlock()
	return valor, existe
}
`),
			Tests: code(`package main

import (
	"sync"
	"testing"
)

func TestMapaSeguro(t *testing.T) {
	mapa := NovoMapaSeguro()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(valor int) {
			defer wg.Done()
			mapa.Definir("contador", valor)
		}(i)
	}
	wg.Wait()
	if _, existe := mapa.Obter("contador"); !existe {
		t.Fatal("a chave deveria existir")
	}
}
`),
		},
		{
			Path:        "nivel_4_concorrencia/ex78_context_cancel",
			Title:       "Exercício 78 — Cancelamento com context",
			Description: "Cancele uma goroutine produtora usando context.WithCancel ou um contexto derivado.",
			Response: code(`package main

import "context"

func TrabalharComContexto(ctx context.Context, passos int) <-chan int {
	resultado := make(chan int)
	go func() {
		defer close(resultado)
		for passo := 0; passo < passos; passo++ {
			select {
			case <-ctx.Done():
				return
			case resultado <- passo:
			}
		}
	}()
	return resultado
}
`),
			Tests: code(`package main

import (
	"context"
	"testing"
	"time"
)

func TestTrabalharComContexto(t *testing.T) {
	ctx, cancelar := context.WithCancel(context.Background())
	canal := TrabalharComContexto(ctx, 100000)
	select {
	case <-canal:
		cancelar()
	case <-time.After(time.Second):
		cancelar()
		t.Fatal("a goroutine não produziu valor")
	}
	select {
	case _, ok := <-canal:
		for ok {
			_, ok = <-canal
		}
	case <-time.After(time.Second):
		t.Fatal("a goroutine não encerrou após cancelamento")
	}
}
`),
		},
		{
			Path:        "nivel_4_concorrencia/ex79_busca_arquivos_concorrente",
			Title:       "Exercício 79 — Busca concorrente em arquivos",
			Description: "Procure um termo em vários arquivos de texto simultaneamente e retorne os caminhos encontrados.",
			Response: code(`package main

import (
	"os"
	"sort"
	"strings"
	"sync"
)

func BuscarTermoArquivos(caminhos []string, termo string) []string {
	resultados := make(chan string, len(caminhos))
	var wg sync.WaitGroup
	for _, caminho := range caminhos {
		caminho := caminho
		wg.Add(1)
		go func() {
			defer wg.Done()
			conteudo, err := os.ReadFile(caminho)
			if err == nil && strings.Contains(string(conteudo), termo) {
				resultados <- caminho
			}
		}()
	}
	go func() {
		wg.Wait()
		close(resultados)
	}()
	var encontrados []string
	for caminho := range resultados {
		encontrados = append(encontrados, caminho)
	}
	sort.Strings(encontrados)
	return encontrados
}
`),
			Tests: code(`package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBuscarTermoArquivos(t *testing.T) {
	diretorio := t.TempDir()
	um := filepath.Join(diretorio, "um.txt")
	dois := filepath.Join(diretorio, "dois.txt")
	if err := os.WriteFile(um, []byte("tem Go aqui"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dois, []byte("não tem a palavra"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := BuscarTermoArquivos([]string{dois, um}, "Go")
	if want := []string{um}; !reflect.DeepEqual(got, want) {
		t.Fatalf("BuscarTermoArquivos() = %v, want %v", got, want)
	}
}
`),
		},
		{
			Path:        "nivel_4_concorrencia/ex80_barreira_sincronizacao",
			Title:       "Exercício 80 — Barreira de sincronização",
			Description: "Faça um grupo de goroutines esperar no mesmo ponto antes de prosseguir.",
			Response: code(`package main

import "sync"

type Barreira struct {
	total    int
	chegadas int
	mu       sync.Mutex
	cond     *sync.Cond
}

func NovaBarreira(total int) *Barreira {
	if total < 1 {
		total = 1
	}
	barreira := &Barreira{total: total}
	barreira.cond = sync.NewCond(&barreira.mu)
	return barreira
}

func (b *Barreira) Aguardar() {
	b.mu.Lock()
	b.chegadas++
	if b.chegadas >= b.total {
		b.cond.Broadcast()
		b.mu.Unlock()
		return
	}
	for b.chegadas < b.total {
		b.cond.Wait()
	}
	b.mu.Unlock()
}
`),
			Tests: code(`package main

import (
	"testing"
	"time"
)

func TestBarreira(t *testing.T) {
	barreira := NovaBarreira(3)
	passaram := make(chan struct{}, 3)
	for i := 0; i < 3; i++ {
		go func() {
			barreira.Aguardar()
			passaram <- struct{}{}
		}()
	}
	for i := 0; i < 3; i++ {
		select {
		case <-passaram:
		case <-time.After(time.Second):
			t.Fatal("nem todas as goroutines passaram pela barreira")
		}
	}
}
`),
		},
	}
}
