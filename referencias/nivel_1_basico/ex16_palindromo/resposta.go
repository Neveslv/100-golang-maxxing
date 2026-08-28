package referencia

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
