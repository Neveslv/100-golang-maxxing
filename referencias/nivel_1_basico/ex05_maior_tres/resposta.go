package referencia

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
