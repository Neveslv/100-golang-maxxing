package main

import "strings"

func ContarPalavras(frase string) int {
	return len(strings.Fields(frase))
}
