package referencia

func EstadoNumero(numero int) string {
	if numero > 0 {
		return "Positivo"
	}
	if numero < 0 {
		return "Negativo"
	}
	return "Zero"
}
