package referencia

func EhBissexto(ano int) bool {
	return ano%400 == 0 || (ano%4 == 0 && ano%100 != 0)
}
