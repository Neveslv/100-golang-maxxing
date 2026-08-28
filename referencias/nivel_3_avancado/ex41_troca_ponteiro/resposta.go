package referencia

func Trocar(a, b *int) {
	if a == nil || b == nil {
		return
	}
	*a, *b = *b, *a
}
