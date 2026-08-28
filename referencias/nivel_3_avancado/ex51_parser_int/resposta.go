package referencia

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
