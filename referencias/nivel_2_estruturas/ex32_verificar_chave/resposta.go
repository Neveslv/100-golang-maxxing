package referencia

func ExisteChave(mapa map[string]string, chave string) bool {
	_, existe := mapa[chave]
	return existe
}
