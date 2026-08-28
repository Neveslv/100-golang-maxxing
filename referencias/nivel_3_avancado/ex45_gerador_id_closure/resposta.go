package referencia

func GeradorID(inicial int) func() int {
	proximo := inicial
	return func() int {
		proximo++
		return proximo
	}
}
