package main

func nivel1() []Exercise {
	return []Exercise{
		{
			Path:        "nivel_1_basico/ex01_ola",
			Title:       "Exercício 01 — Olá, Mundo",
			Description: "Crie uma função OlaMundo() que retorne exatamente a string Olá, Mundo.",
			Response: code(`package main

func OlaMundo() string {
	return "Olá, Mundo"
}
`),
			Tests: code(`package main

import "testing"

func TestOlaMundo(t *testing.T) {
	if got := OlaMundo(); got != "Olá, Mundo" {
		t.Fatalf("OlaMundo() = %q, want %q", got, "Olá, Mundo")
	}
}
`),
		},
		{
			Path:        "nivel_1_basico/ex02_soma",
			Title:       "Exercício 02 — Soma",
			Description: "Receba dois inteiros e retorne a soma deles na função Soma.",
			Response: code(`package main

func Soma(a, b int) int {
	return a + b
}
`),
			Tests: code(`package main

import "testing"

func TestSoma(t *testing.T) {
	testes := []struct {
		a, b, want int
	}{
		{2, 3, 5},
		{-4, 7, 3},
	}
	for _, tt := range testes {
		if got := Soma(tt.a, tt.b); got != tt.want {
			t.Errorf("Soma(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}
`),
		},
		{
			Path:        "nivel_1_basico/ex03_par_impar",
			Title:       "Exercício 03 — Par ou ímpar",
			Description: "Implemente EhPar para informar se um inteiro é par.",
			Response: code(`package main

func EhPar(numero int) bool {
	return numero%2 == 0
}
`),
			Tests: code(`package main

import "testing"

func TestEhPar(t *testing.T) {
	for numero, want := range map[int]bool{0: true, 2: true, 7: false, -4: true} {
		if got := EhPar(numero); got != want {
			t.Errorf("EhPar(%d) = %v, want %v", numero, got, want)
		}
	}
}
`),
		},
		{
			Path:        "nivel_1_basico/ex04_temperatura",
			Title:       "Exercício 04 — Temperatura",
			Description: "Converta Celsius para Fahrenheit usando Fahrenheit = Celsius*9/5 + 32.",
			Response: code(`package main

func CelsiusParaFahrenheit(celsius float64) float64 {
	return celsius*9/5 + 32
}
`),
			Tests: code(`package main

import "testing"

func TestCelsiusParaFahrenheit(t *testing.T) {
	casos := []struct {
		celsius, want float64
	}{
		{0, 32},
		{100, 212},
		{-40, -40},
	}
	for _, tt := range casos {
		if got := CelsiusParaFahrenheit(tt.celsius); got != tt.want {
			t.Errorf("CelsiusParaFahrenheit(%v) = %v, want %v", tt.celsius, got, tt.want)
		}
	}
}
`),
		},
		{
			Path:        "nivel_1_basico/ex05_maior_tres",
			Title:       "Exercício 05 — Maior de três",
			Description: "Retorne o maior entre três inteiros usando a função MaiorDeTres.",
			Response: code(`package main

func MaiorDeTres(a, b, c int) int {
	maior := a
	if b > maior {
		maior = b
	}
	if c > maior {
		maior = c
	}
	return maior
}
`),
			Tests: code(`package main

import "testing"

func TestMaiorDeTres(t *testing.T) {
	casos := []struct {
		a, b, c, want int
	}{
		{1, 9, 3, 9},
		{-5, -2, -8, -2},
		{4, 4, 1, 4},
	}
	for _, tt := range casos {
		if got := MaiorDeTres(tt.a, tt.b, tt.c); got != tt.want {
			t.Errorf("MaiorDeTres(%d, %d, %d) = %d, want %d", tt.a, tt.b, tt.c, got, tt.want)
		}
	}
}
`),
		},
		{
			Path:        "nivel_1_basico/ex06_fatorial",
			Title:       "Exercício 06 — Fatorial",
			Description: "Calcule o fatorial com um loop for na função Fatorial; para números negativos retorne zero.",
			Response: code(`package main

func Fatorial(numero int) int {
	if numero < 0 {
		return 0
	}
	resultado := 1
	for i := 2; i <= numero; i++ {
		resultado *= i
	}
	return resultado
}
`),
			Tests: code(`package main

import "testing"

func TestFatorial(t *testing.T) {
	casos := map[int]int{0: 1, 1: 1, 5: 120, -1: 0}
	for entrada, want := range casos {
		if got := Fatorial(entrada); got != want {
			t.Errorf("Fatorial(%d) = %d, want %d", entrada, got, want)
		}
	}
}
`),
		},
		{
			Path:        "nivel_1_basico/ex07_calculadora",
			Title:       "Exercício 07 — Calculadora",
			Description: "Aceite dois números e um operador (+, -, *, /), retornando o resultado ou um erro.",
			Response: code(`package main

import "errors"

func Calculadora(a, b float64, operador rune) (float64, error) {
	switch operador {
	case '+':
		return a + b, nil
	case '-':
		return a - b, nil
	case '*':
		return a * b, nil
	case '/':
		if b == 0 {
			return 0, errors.New("divisão por zero")
		}
		return a / b, nil
	default:
		return 0, errors.New("operador inválido")
	}
}
`),
			Tests: code(`package main

import "testing"

func TestCalculadora(t *testing.T) {
	casos := []struct {
		a, b float64
		operador rune
		want float64
	}{
		{8, 2, '+', 10},
		{8, 2, '-', 6},
		{8, 2, '*', 16},
		{8, 2, '/', 4},
	}
	for _, tt := range casos {
		got, err := Calculadora(tt.a, tt.b, tt.operador)
		if err != nil || got != tt.want {
			t.Errorf("Calculadora(%v, %v, %q) = %v, %v; want %v, nil", tt.a, tt.b, tt.operador, got, err, tt.want)
		}
	}
	if _, err := Calculadora(1, 0, '/'); err == nil {
		t.Fatal("divisão por zero deveria retornar erro")
	}
	if _, err := Calculadora(1, 1, '%'); err == nil {
		t.Fatal("operador inválido deveria retornar erro")
	}
}
`),
		},
		{
			Path:        "nivel_1_basico/ex08_estado_numero",
			Title:       "Exercício 08 — Estado do número",
			Description: "Retorne Positivo, Negativo ou Zero conforme o valor recebido.",
			Response: code(`package main

func EstadoNumero(numero int) string {
	if numero > 0 {
		return "Positivo"
	}
	if numero < 0 {
		return "Negativo"
	}
	return "Zero"
}
`),
			Tests: code(`package main

import "testing"

func TestEstadoNumero(t *testing.T) {
	casos := map[int]string{10: "Positivo", -2: "Negativo", 0: "Zero"}
	for entrada, want := range casos {
		if got := EstadoNumero(entrada); got != want {
			t.Errorf("EstadoNumero(%d) = %q, want %q", entrada, got, want)
		}
	}
}
`),
		},
		{
			Path:        "nivel_1_basico/ex09_media_notas",
			Title:       "Exercício 09 — Média de notas",
			Description: "Receba três notas e informe aprovação quando a média for maior ou igual a 6.",
			Response: code(`package main

func Aprovado(nota1, nota2, nota3 float64) bool {
	return (nota1+nota2+nota3)/3 >= 6
}
`),
			Tests: code(`package main

import "testing"

func TestAprovado(t *testing.T) {
	casos := []struct {
		notas [3]float64
		want bool
	}{
		{[3]float64{6, 6, 6}, true},
		{[3]float64{5, 6, 5}, false},
	}
	for _, tt := range casos {
		if got := Aprovado(tt.notas[0], tt.notas[1], tt.notas[2]); got != tt.want {
			t.Errorf("Aprovado(%v) = %v, want %v", tt.notas, got, tt.want)
		}
	}
}
`),
		},
		{
			Path:        "nivel_1_basico/ex10_ano_bissexto",
			Title:       "Exercício 10 — Ano bissexto",
			Description: "Valide as regras do calendário gregoriano para um ano bissexto.",
			Response: code(`package main

func EhBissexto(ano int) bool {
	return ano%400 == 0 || (ano%4 == 0 && ano%100 != 0)
}
`),
			Tests: code(`package main

import "testing"

func TestEhBissexto(t *testing.T) {
	casos := map[int]bool{2024: true, 1900: false, 2000: true, 2023: false}
	for ano, want := range casos {
		if got := EhBissexto(ano); got != want {
			t.Errorf("EhBissexto(%d) = %v, want %v", ano, got, want)
		}
	}
}
`),
		},
		{
			Path:        "nivel_1_basico/ex11_tabuada",
			Title:       "Exercício 11 — Tabuada",
			Description: "Retorne as dez linhas da tabuada de um número no formato N x I = Resultado.",
			Response: code(`package main

import "fmt"

func Tabuada(numero int) []string {
	resultado := make([]string, 0, 10)
	for i := 1; i <= 10; i++ {
		resultado = append(resultado, fmt.Sprintf("%d x %d = %d", numero, i, numero*i))
	}
	return resultado
}
`),
			Tests: code(`package main

import (
	"reflect"
	"testing"
)

func TestTabuada(t *testing.T) {
	want := []string{"3 x 1 = 3", "3 x 2 = 6", "3 x 3 = 9", "3 x 4 = 12", "3 x 5 = 15", "3 x 6 = 18", "3 x 7 = 21", "3 x 8 = 24", "3 x 9 = 27", "3 x 10 = 30"}
	if got := Tabuada(3); !reflect.DeepEqual(got, want) {
		t.Fatalf("Tabuada(3) = %v, want %v", got, want)
	}
}
`),
		},
		{
			Path:        "nivel_1_basico/ex12_contador_vogais",
			Title:       "Exercício 12 — Contador de vogais",
			Description: "Conte vogais, sem diferenciar maiúsculas, minúsculas ou acentos comuns.",
			Response: code(`package main

import "strings"

func ContarVogais(texto string) int {
	contador := 0
	for _, caractere := range strings.ToLower(texto) {
		switch caractere {
		case 'a', 'e', 'i', 'o', 'u', 'á', 'é', 'í', 'ó', 'ú', 'â', 'ê', 'ô', 'ã', 'õ', 'à':
			contador++
		}
	}
	return contador
}
`),
			Tests: code(`package main

import "testing"

func TestContarVogais(t *testing.T) {
	casos := map[string]int{"Olá, Mundo!": 4, "xyz": 0, "AEIOU": 5}
	for entrada, want := range casos {
		if got := ContarVogais(entrada); got != want {
			t.Errorf("ContarVogais(%q) = %d, want %d", entrada, got, want)
		}
	}
}
`),
		},
		{
			Path:        "nivel_1_basico/ex13_inversor_string",
			Title:       "Exercício 13 — Inversor de string",
			Description: "Inverta uma string preservando corretamente caracteres Unicode.",
			Response: code(`package main

func InverterString(texto string) string {
	caracteres := []rune(texto)
	for esquerda, direita := 0, len(caracteres)-1; esquerda < direita; esquerda, direita = esquerda+1, direita-1 {
		caracteres[esquerda], caracteres[direita] = caracteres[direita], caracteres[esquerda]
	}
	return string(caracteres)
}
`),
			Tests: code(`package main

import "testing"

func TestInverterString(t *testing.T) {
	casos := map[string]string{"Go": "oG", "Olá": "álO", "": ""}
	for entrada, want := range casos {
		if got := InverterString(entrada); got != want {
			t.Errorf("InverterString(%q) = %q, want %q", entrada, got, want)
		}
	}
}
`),
		},
		{
			Path:        "nivel_1_basico/ex14_verificador_primo",
			Title:       "Exercício 14 — Verificador de primo",
			Description: "Determine se um inteiro maior que um é primo, testando divisores até a raiz.",
			Response: code(`package main

func EhPrimo(numero int) bool {
	if numero < 2 {
		return false
	}
	for divisor := 2; divisor <= numero/divisor; divisor++ {
		if numero%divisor == 0 {
			return false
		}
	}
	return true
}
`),
			Tests: code(`package main

import "testing"

func TestEhPrimo(t *testing.T) {
	casos := map[int]bool{1: false, 2: true, 17: true, 18: false, -3: false}
	for entrada, want := range casos {
		if got := EhPrimo(entrada); got != want {
			t.Errorf("EhPrimo(%d) = %v, want %v", entrada, got, want)
		}
	}
}
`),
		},
		{
			Path:        "nivel_1_basico/ex15_soma_n",
			Title:       "Exercício 15 — Soma de 1 até N",
			Description: "Calcule a soma de todos os inteiros de 1 até N; para N menor que um, retorne zero.",
			Response: code(`package main

func SomaAteN(n int) int {
	if n < 1 {
		return 0
	}
	soma := 0
	for numero := 1; numero <= n; numero++ {
		soma += numero
	}
	return soma
}
`),
			Tests: code(`package main

import "testing"

func TestSomaAteN(t *testing.T) {
	casos := map[int]int{1: 1, 5: 15, 0: 0, -2: 0}
	for entrada, want := range casos {
		if got := SomaAteN(entrada); got != want {
			t.Errorf("SomaAteN(%d) = %d, want %d", entrada, got, want)
		}
	}
}
`),
		},
		{
			Path:        "nivel_1_basico/ex16_palindromo",
			Title:       "Exercício 16 — Palíndromo",
			Description: "Verifique se uma palavra é um palíndromo ignorando caixa e caracteres não alfanuméricos.",
			Response: code(`package main

import (
	"strings"
	"unicode"
)

func EhPalindromo(texto string) bool {
	var normalizado []rune
	for _, caractere := range strings.ToLower(texto) {
		if unicode.IsLetter(caractere) || unicode.IsDigit(caractere) {
			normalizado = append(normalizado, caractere)
		}
	}
	for esquerda, direita := 0, len(normalizado)-1; esquerda < direita; esquerda, direita = esquerda+1, direita-1 {
		if normalizado[esquerda] != normalizado[direita] {
			return false
		}
	}
	return true
}
`),
			Tests: code(`package main

import "testing"

func TestEhPalindromo(t *testing.T) {
	casos := map[string]bool{"radar": true, "A base do teto desaba": true, "golang": false, "": true}
	for entrada, want := range casos {
		if got := EhPalindromo(entrada); got != want {
			t.Errorf("EhPalindromo(%q) = %v, want %v", entrada, got, want)
		}
	}
}
`),
		},
		{
			Path:        "nivel_1_basico/ex17_conversor_minutos",
			Title:       "Exercício 17 — Conversor de minutos",
			Description: "Transforme minutos totais no formato Xh Ym.",
			Response: code(`package main

import "fmt"

func ConverterMinutos(minutos int) string {
	if minutos < 0 {
		minutos = 0
	}
	return fmt.Sprintf("%dh %dm", minutos/60, minutos%60)
}
`),
			Tests: code(`package main

import "testing"

func TestConverterMinutos(t *testing.T) {
	casos := map[int]string{0: "0h 0m", 90: "1h 30m", 125: "2h 5m", -1: "0h 0m"}
	for entrada, want := range casos {
		if got := ConverterMinutos(entrada); got != want {
			t.Errorf("ConverterMinutos(%d) = %q, want %q", entrada, got, want)
		}
	}
}
`),
		},
		{
			Path:        "nivel_1_basico/ex18_desconto",
			Title:       "Exercício 18 — Desconto",
			Description: "Calcule o valor final de um preço aplicando uma porcentagem de desconto.",
			Response: code(`package main

func AplicarDesconto(preco, percentual float64) float64 {
	return preco * (1 - percentual/100)
}
`),
			Tests: code(`package main

import "testing"

func TestAplicarDesconto(t *testing.T) {
	if got := AplicarDesconto(100, 10); got != 90 {
		t.Fatalf("AplicarDesconto(100, 10) = %v, want 90", got)
	}
	if got := AplicarDesconto(80, 25); got != 60 {
		t.Fatalf("AplicarDesconto(80, 25) = %v, want 60", got)
	}
}
`),
		},
		{
			Path:        "nivel_1_basico/ex19_metros_cm",
			Title:       "Exercício 19 — Metros para centímetros",
			Description: "Converta uma medida em metros para centímetros usando float64.",
			Response: code(`package main

func MetrosParaCentimetros(metros float64) float64 {
	return metros * 100
}
`),
			Tests: code(`package main

import "testing"

func TestMetrosParaCentimetros(t *testing.T) {
	casos := map[float64]float64{1: 100, 2.5: 250, 0: 0}
	for entrada, want := range casos {
		if got := MetrosParaCentimetros(entrada); got != want {
			t.Errorf("MetrosParaCentimetros(%v) = %v, want %v", entrada, got, want)
		}
	}
}
`),
		},
		{
			Path:        "nivel_1_basico/ex20_fibonacci",
			Title:       "Exercício 20 — Fibonacci",
			Description: "Retorne iterativamente o termo N da sequência de Fibonacci, começando em F0 = 0.",
			Response: code(`package main

func Fibonacci(n int) int {
	if n < 0 {
		return 0
	}
	a, b := 0, 1
	for i := 0; i < n; i++ {
		a, b = b, a+b
	}
	return a
}
`),
			Tests: code(`package main

import "testing"

func TestFibonacci(t *testing.T) {
	casos := map[int]int{0: 0, 1: 1, 2: 1, 7: 13, -1: 0}
	for entrada, want := range casos {
		if got := Fibonacci(entrada); got != want {
			t.Errorf("Fibonacci(%d) = %d, want %d", entrada, got, want)
		}
	}
}
`),
		},
	}
}
