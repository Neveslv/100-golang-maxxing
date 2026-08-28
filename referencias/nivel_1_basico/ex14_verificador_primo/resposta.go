package referencia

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
