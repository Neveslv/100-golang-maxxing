package referencia

import "fmt"

func Tabuada(numero int) []string {
	resultado := make([]string, 0, 10)
	for i := 1; i <= 10; i++ {
		resultado = append(resultado, fmt.Sprintf("%d x %d = %d", numero, i, numero*i))
	}
	return resultado
}
