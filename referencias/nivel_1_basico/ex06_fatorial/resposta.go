package referencia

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
