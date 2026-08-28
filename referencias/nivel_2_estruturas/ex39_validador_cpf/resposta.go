package referencia

func ValidarCPF(cpf string) bool {
	if len(cpf) != 11 {
		return false
	}
	for _, caractere := range cpf {
		if caractere < '0' || caractere > '9' {
			return false
		}
	}
	return true
}
