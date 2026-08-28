package referencia

func IncrementarComRegistro(contador *int, registro *[]int) {
	if contador == nil || registro == nil {
		return
	}
	defer func() {
		*registro = append(*registro, *contador)
	}()
	(*contador)++
}
