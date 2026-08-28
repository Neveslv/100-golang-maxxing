package referencia

func MesclarMapas(primeiro, segundo map[string]float64) map[string]float64 {
	resultado := make(map[string]float64, len(primeiro)+len(segundo))
	for estudante, nota := range primeiro {
		resultado[estudante] = nota
	}
	for estudante, nota := range segundo {
		resultado[estudante] = nota
	}
	return resultado
}
