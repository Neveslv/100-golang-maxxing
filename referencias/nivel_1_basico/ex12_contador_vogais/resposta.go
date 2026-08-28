package referencia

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
