package referencia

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
