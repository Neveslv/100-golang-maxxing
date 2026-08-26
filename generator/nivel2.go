package main

func nivel2() []Exercise {
	return []Exercise{
		{
			Path:        "nivel_2_estruturas/ex21_inverter_slice",
			Title:       "Exercício 21 — Inverter slice",
			Description: "Receba um slice de inteiros e retorne uma nova versão invertida.",
			Response: code(`package main

func InverterSlice(valores []int) []int {
	resultado := make([]int, len(valores))
	for i, valor := range valores {
		resultado[len(valores)-1-i] = valor
	}
	return resultado
}
`),
			Tests: code(`package main

import (
	"reflect"
	"testing"
)

func TestInverterSlice(t *testing.T) {
	entrada := []int{1, 2, 3, 4}
	want := []int{4, 3, 2, 1}
	if got := InverterSlice(entrada); !reflect.DeepEqual(got, want) {
		t.Fatalf("InverterSlice(%v) = %v, want %v", entrada, got, want)
	}
	if !reflect.DeepEqual(entrada, []int{1, 2, 3, 4}) {
		t.Fatal("a entrada não deveria ser alterada")
	}
}
`),
		},
		{
			Path:        "nivel_2_estruturas/ex22_maior_menor",
			Title:       "Exercício 22 — Maior e menor",
			Description: "Retorne o menor e o maior valor de uma lista; em lista vazia, retorne zero e zero.",
			Response: code(`package main

func MenorEMaior(valores []int) (int, int) {
	if len(valores) == 0 {
		return 0, 0
	}
	menor, maior := valores[0], valores[0]
	for _, valor := range valores[1:] {
		if valor < menor {
			menor = valor
		}
		if valor > maior {
			maior = valor
		}
	}
	return menor, maior
}
`),
			Tests: code(`package main

import "testing"

func TestMenorEMaior(t *testing.T) {
	menor, maior := MenorEMaior([]int{8, -2, 5, 10})
	if menor != -2 || maior != 10 {
		t.Fatalf("MenorEMaior() = %d, %d; want -2, 10", menor, maior)
	}
	menor, maior = MenorEMaior(nil)
	if menor != 0 || maior != 0 {
		t.Fatalf("lista vazia = %d, %d; want 0, 0", menor, maior)
	}
}
`),
		},
		{
			Path:        "nivel_2_estruturas/ex23_remover_duplicados",
			Title:       "Exercício 23 — Remover duplicados",
			Description: "Elimine repetições preservando a primeira ocorrência de cada inteiro.",
			Response: code(`package main

func RemoverDuplicados(valores []int) []int {
	vistos := make(map[int]bool)
	resultado := make([]int, 0, len(valores))
	for _, valor := range valores {
		if !vistos[valor] {
			vistos[valor] = true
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

func TestRemoverDuplicados(t *testing.T) {
	got := RemoverDuplicados([]int{3, 1, 3, 2, 1, 2})
	want := []int{3, 1, 2}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("RemoverDuplicados() = %v, want %v", got, want)
	}
}
`),
		},
		{
			Path:        "nivel_2_estruturas/ex24_frequencia_caracteres",
			Title:       "Exercício 24 — Frequência de caracteres",
			Description: "Conte cada letra em um map, ignorando diferença entre maiúsculas e minúsculas.",
			Response: code(`package main

import (
	"strings"
	"unicode"
)

func FrequenciaCaracteres(texto string) map[rune]int {
	frequencias := make(map[rune]int)
	for _, caractere := range strings.ToLower(texto) {
		if unicode.IsLetter(caractere) {
			frequencias[caractere]++
		}
	}
	return frequencias
}
`),
			Tests: code(`package main

import (
	"reflect"
	"testing"
)

func TestFrequenciaCaracteres(t *testing.T) {
	got := FrequenciaCaracteres("Abba!")
	want := map[rune]int{'a': 2, 'b': 2}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FrequenciaCaracteres() = %v, want %v", got, want)
	}
}
`),
		},
		{
			Path:        "nivel_2_estruturas/ex25_soma_diagonal",
			Title:       "Exercício 25 — Soma diagonal",
			Description: "Calcule a soma da diagonal principal de uma matriz 3x3.",
			Response: code(`package main

func SomaDiagonal(matriz [3][3]int) int {
	soma := 0
	for i := 0; i < 3; i++ {
		soma += matriz[i][i]
	}
	return soma
}
`),
			Tests: code(`package main

import "testing"

func TestSomaDiagonal(t *testing.T) {
	matriz := [3][3]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	if got := SomaDiagonal(matriz); got != 15 {
		t.Fatalf("SomaDiagonal() = %d, want 15", got)
	}
}
`),
		},
		{
			Path:        "nivel_2_estruturas/ex26_filtrar_pares",
			Title:       "Exercício 26 — Filtrar pares",
			Description: "Retorne somente os números pares de um slice.",
			Response: code(`package main

func FiltrarPares(valores []int) []int {
	resultado := make([]int, 0, len(valores))
	for _, valor := range valores {
		if valor%2 == 0 {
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

func TestFiltrarPares(t *testing.T) {
	got := FiltrarPares([]int{1, 2, 3, 4, 6})
	if want := []int{2, 4, 6}; !reflect.DeepEqual(got, want) {
		t.Fatalf("FiltrarPares() = %v, want %v", got, want)
	}
}
`),
		},
		{
			Path:        "nivel_2_estruturas/ex27_mesclar_maps",
			Title:       "Exercício 27 — Mesclar maps",
			Description: "Una dois maps de estudante e nota; em conflito, o segundo map prevalece.",
			Response: code(`package main

func MesclarMapas(primeiro, segundo map[string]float64) map[string]float64 {
	resultado := make(map[string]float64, len(primeiro)+len(segundo))
	for estudante, nota := range primeiro {
		resultado[estudante] = nota
	}
	for estudante, nota := range segundo {
		resultado[estudante] = nota
	}
	return resultado
}
`),
			Tests: code(`package main

import (
	"reflect"
	"testing"
)

func TestMesclarMapas(t *testing.T) {
	got := MesclarMapas(map[string]float64{"Ana": 8, "Bia": 7}, map[string]float64{"Bia": 9, "Caio": 6})
	want := map[string]float64{"Ana": 8, "Bia": 9, "Caio": 6}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("MesclarMapas() = %v, want %v", got, want)
	}
}
`),
		},
		{
			Path:        "nivel_2_estruturas/ex28_struct_pessoa",
			Title:       "Exercício 28 — Struct Pessoa",
			Description: "Crie Pessoa com Nome e Idade e um método EhMaiorDeIdade.",
			Response: code(`package main

type Pessoa struct {
	Nome  string
	Idade int
}

func (p Pessoa) EhMaiorDeIdade() bool {
	return p.Idade >= 18
}
`),
			Tests: code(`package main

import "testing"

func TestPessoaEhMaiorDeIdade(t *testing.T) {
	if !(Pessoa{Nome: "Ana", Idade: 18}).EhMaiorDeIdade() {
		t.Fatal("idade 18 deveria ser maioridade")
	}
	if (Pessoa{Idade: 17}).EhMaiorDeIdade() {
		t.Fatal("idade 17 não deveria ser maioridade")
	}
}
`),
		},
		{
			Path:        "nivel_2_estruturas/ex29_media_slice",
			Title:       "Exercício 29 — Média de slice",
			Description: "Calcule a média aritmética de um slice de float64; slice vazio retorna zero.",
			Response: code(`package main

func Media(valores []float64) float64 {
	if len(valores) == 0 {
		return 0
	}
	soma := 0.0
	for _, valor := range valores {
		soma += valor
	}
	return soma / float64(len(valores))
}
`),
			Tests: code(`package main

import "testing"

func TestMedia(t *testing.T) {
	if got := Media([]float64{5, 7, 9}); got != 7 {
		t.Fatalf("Media() = %v, want 7", got)
	}
	if got := Media(nil); got != 0 {
		t.Fatalf("Media(nil) = %v, want 0", got)
	}
}
`),
		},
		{
			Path:        "nivel_2_estruturas/ex30_busca_linear",
			Title:       "Exercício 30 — Busca linear",
			Description: "Retorne o índice de um elemento no slice ou -1 quando ele não existir.",
			Response: code(`package main

func BuscaLinear(valores []int, alvo int) int {
	for indice, valor := range valores {
		if valor == alvo {
			return indice
		}
	}
	return -1
}
`),
			Tests: code(`package main

import "testing"

func TestBuscaLinear(t *testing.T) {
	valores := []int{4, 8, 15}
	if got := BuscaLinear(valores, 8); got != 1 {
		t.Fatalf("BuscaLinear() = %d, want 1", got)
	}
	if got := BuscaLinear(valores, 9); got != -1 {
		t.Fatalf("BuscaLinear() = %d, want -1", got)
	}
}
`),
		},
		{
			Path:        "nivel_2_estruturas/ex31_ordenar_produtos",
			Title:       "Exercício 31 — Ordenar produtos",
			Description: "Ordene produtos por preço crescente sem alterar o slice original.",
			Response: code(`package main

import "sort"

type Produto struct {
	Nome  string
	Preco float64
}

func OrdenarProdutos(produtos []Produto) []Produto {
	resultado := append([]Produto(nil), produtos...)
	sort.Slice(resultado, func(i, j int) bool {
		return resultado[i].Preco < resultado[j].Preco
	})
	return resultado
}
`),
			Tests: code(`package main

import (
	"reflect"
	"testing"
)

func TestOrdenarProdutos(t *testing.T) {
	entrada := []Produto{{"C", 30}, {"A", 10}, {"B", 20}}
	got := OrdenarProdutos(entrada)
	want := []Produto{{"A", 10}, {"B", 20}, {"C", 30}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("OrdenarProdutos() = %v, want %v", got, want)
	}
	if entrada[0].Nome != "C" {
		t.Fatal("o slice original não deveria ser alterado")
	}
}
`),
		},
		{
			Path:        "nivel_2_estruturas/ex32_verificar_chave",
			Title:       "Exercício 32 — Verificar chave",
			Description: "Verifique se uma chave específica existe em um map.",
			Response: code(`package main

func ExisteChave(mapa map[string]string, chave string) bool {
	_, existe := mapa[chave]
	return existe
}
`),
			Tests: code(`package main

import "testing"

func TestExisteChave(t *testing.T) {
	mapa := map[string]string{"nome": "Ana"}
	if !ExisteChave(mapa, "nome") {
		t.Fatal("chave existente deveria ser encontrada")
	}
	if ExisteChave(mapa, "idade") {
		t.Fatal("chave ausente não deveria ser encontrada")
	}
}
`),
		},
		{
			Path:        "nivel_2_estruturas/ex33_concatenar_slices",
			Title:       "Exercício 33 — Concatenar slices alternadamente",
			Description: "Una dois slices de strings intercalando um elemento de cada vez.",
			Response: code(`package main

func AlternarSlices(primeiro, segundo []string) []string {
	resultado := make([]string, 0, len(primeiro)+len(segundo))
	for i := 0; i < len(primeiro) || i < len(segundo); i++ {
		if i < len(primeiro) {
			resultado = append(resultado, primeiro[i])
		}
		if i < len(segundo) {
			resultado = append(resultado, segundo[i])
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

func TestAlternarSlices(t *testing.T) {
	got := AlternarSlices([]string{"a", "c"}, []string{"b", "d", "e"})
	want := []string{"a", "b", "c", "d", "e"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("AlternarSlices() = %v, want %v", got, want)
	}
}
`),
		},
		{
			Path:        "nivel_2_estruturas/ex34_contador_palavras",
			Title:       "Exercício 34 — Contador de palavras",
			Description: "Conte palavras em uma frase, ignorando espaços extras.",
			Response: code(`package main

import "strings"

func ContarPalavras(frase string) int {
	return len(strings.Fields(frase))
}
`),
			Tests: code(`package main

import "testing"

func TestContarPalavras(t *testing.T) {
	casos := map[string]int{"Go é simples": 3, "  uma   frase ": 2, "": 0}
	for entrada, want := range casos {
		if got := ContarPalavras(entrada); got != want {
			t.Errorf("ContarPalavras(%q) = %d, want %d", entrada, got, want)
		}
	}
}
`),
		},
		{
			Path:        "nivel_2_estruturas/ex35_struct_retangulo",
			Title:       "Exercício 35 — Struct Retângulo",
			Description: "Crie Retangulo com métodos Area e Perimetro.",
			Response: code(`package main

type Retangulo struct {
	Largura float64
	Altura  float64
}

func (r Retangulo) Area() float64 {
	return r.Largura * r.Altura
}

func (r Retangulo) Perimetro() float64 {
	return 2 * (r.Largura + r.Altura)
}
`),
			Tests: code(`package main

import "testing"

func TestRetangulo(t *testing.T) {
	retangulo := Retangulo{Largura: 4, Altura: 3}
	if got := retangulo.Area(); got != 12 {
		t.Errorf("Area() = %v, want 12", got)
	}
	if got := retangulo.Perimetro(); got != 14 {
		t.Errorf("Perimetro() = %v, want 14", got)
	}
}
`),
		},
		{
			Path:        "nivel_2_estruturas/ex36_interseccao_slices",
			Title:       "Exercício 36 — Interseção de slices",
			Description: "Retorne os elementos comuns aos dois slices, sem repetir valores.",
			Response: code(`package main

func Interseccao(primeiro, segundo []int) []int {
	presentes := make(map[int]bool, len(segundo))
	for _, valor := range segundo {
		presentes[valor] = true
	}
	resultado := make([]int, 0)
	jaAdicionados := make(map[int]bool)
	for _, valor := range primeiro {
		if presentes[valor] && !jaAdicionados[valor] {
			resultado = append(resultado, valor)
			jaAdicionados[valor] = true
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

func TestInterseccao(t *testing.T) {
	got := Interseccao([]int{1, 2, 2, 4}, []int{2, 3, 4})
	want := []int{2, 4}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Interseccao() = %v, want %v", got, want)
	}
}
`),
		},
		{
			Path:        "nivel_2_estruturas/ex37_agrupamento_idade",
			Title:       "Exercício 37 — Agrupamento por idade",
			Description: "Agrupe pessoas nas faixas 0-17, 18-59 e 60+ em um map.",
			Response: code(`package main

type Pessoa struct {
	Nome  string
	Idade int
}

func AgruparPorFaixa(pessoas []Pessoa) map[string][]Pessoa {
	grupos := map[string][]Pessoa{"0-17": {}, "18-59": {}, "60+": {}}
	for _, pessoa := range pessoas {
		faixa := "60+"
		if pessoa.Idade < 18 {
			faixa = "0-17"
		} else if pessoa.Idade < 60 {
			faixa = "18-59"
		}
		grupos[faixa] = append(grupos[faixa], pessoa)
	}
	return grupos
}
`),
			Tests: code(`package main

import "testing"

func TestAgruparPorFaixa(t *testing.T) {
	grupos := AgruparPorFaixa([]Pessoa{{"Ana", 10}, {"Bia", 18}, {"Caio", 60}})
	if len(grupos["0-17"]) != 1 || len(grupos["18-59"]) != 1 || len(grupos["60+"]) != 1 {
		t.Fatalf("grupos inesperados: %#v", grupos)
	}
	if grupos["18-59"][0].Nome != "Bia" {
		t.Fatal("Bia deveria estar na faixa 18-59")
	}
}
`),
		},
		{
			Path:        "nivel_2_estruturas/ex38_substituir_substring",
			Title:       "Exercício 38 — Substituir substring",
			Description: "Troque todas as ocorrências de uma palavra em um texto.",
			Response: code(`package main

import "strings"

func SubstituirSubstring(texto, antigo, novo string) string {
	return strings.ReplaceAll(texto, antigo, novo)
}
`),
			Tests: code(`package main

import "testing"

func TestSubstituirSubstring(t *testing.T) {
	got := SubstituirSubstring("go é legal; go é simples", "go", "Go")
	if got != "Go é legal; Go é simples" {
		t.Fatalf("SubstituirSubstring() = %q", got)
	}
}
`),
		},
		{
			Path:        "nivel_2_estruturas/ex39_validador_cpf",
			Title:       "Exercício 39 — Validador de CPF",
			Description: "Valide se a string possui exatamente 11 dígitos numéricos, sem pontuação.",
			Response: code(`package main

func ValidarCPF(cpf string) bool {
	if len(cpf) != 11 {
		return false
	}
	for _, caractere := range cpf {
		if caractere < '0' || caractere > '9' {
			return false
		}
	}
	return true
}
`),
			Tests: code(`package main

import "testing"

func TestValidarCPF(t *testing.T) {
	casos := map[string]bool{"12345678901": true, "123.456.789-01": false, "123": false, "1234567890a": false}
	for entrada, want := range casos {
		if got := ValidarCPF(entrada); got != want {
			t.Errorf("ValidarCPF(%q) = %v, want %v", entrada, got, want)
		}
	}
}
`),
		},
		{
			Path:        "nivel_2_estruturas/ex40_remover_elemento",
			Title:       "Exercício 40 — Remover elemento",
			Description: "Remova um elemento pelo índice sem alterar o slice original; índice inválido retorna cópia.",
			Response: code(`package main

func RemoverElemento(valores []int, indice int) []int {
	if indice < 0 || indice >= len(valores) {
		return append([]int(nil), valores...)
	}
	resultado := make([]int, 0, len(valores)-1)
	resultado = append(resultado, valores[:indice]...)
	resultado = append(resultado, valores[indice+1:]...)
	return resultado
}
`),
			Tests: code(`package main

import (
	"reflect"
	"testing"
)

func TestRemoverElemento(t *testing.T) {
	entrada := []int{10, 20, 30}
	if got := RemoverElemento(entrada, 1); !reflect.DeepEqual(got, []int{10, 30}) {
		t.Fatalf("remoção = %v", got)
	}
	if !reflect.DeepEqual(entrada, []int{10, 20, 30}) {
		t.Fatal("a entrada não deveria ser alterada")
	}
}
`),
		},
	}
}
