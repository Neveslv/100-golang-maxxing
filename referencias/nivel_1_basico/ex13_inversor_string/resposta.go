package referencia

func InverterString(texto string) string {
	caracteres := []rune(texto)
	for esquerda, direita := 0, len(caracteres)-1; esquerda < direita; esquerda, direita = esquerda+1, direita-1 {
		caracteres[esquerda], caracteres[direita] = caracteres[direita], caracteres[esquerda]
	}
	return string(caracteres)
}
