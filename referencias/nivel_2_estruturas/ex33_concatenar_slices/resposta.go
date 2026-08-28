package referencia

func AlternarSlices(primeiro, segundo []string) []string {
	resultado := make([]string, 0, len(primeiro)+len(segundo))
	for i := 0; i < len(primeiro) || i < len(segundo); i++ {
		if i < len(primeiro) {
			resultado = append(resultado, primeiro[i])
		}
		if i < len(segundo) {
			resultado = append(resultado, segundo[i])
		}
	}
	return resultado
}
