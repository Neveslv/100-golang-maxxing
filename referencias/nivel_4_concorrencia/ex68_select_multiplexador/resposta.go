package referencia

func Multiplexar(primeiro, segundo <-chan string) []string {
	resultado := make([]string, 0)
	for primeiro != nil || segundo != nil {
		select {
		case valor, ok := <-primeiro:
			if !ok {
				primeiro = nil
				continue
			}
			resultado = append(resultado, valor)
		case valor, ok := <-segundo:
			if !ok {
				segundo = nil
				continue
			}
			resultado = append(resultado, valor)
		}
	}
	return resultado
}
