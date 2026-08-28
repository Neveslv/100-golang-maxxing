package referencia

import "errors"

func Calculadora(a, b float64, operador rune) (float64, error) {
	switch operador {
	case '+':
		return a + b, nil
	case '-':
		return a - b, nil
	case '*':
		return a * b, nil
	case '/':
		if b == 0 {
			return 0, errors.New("divisão por zero")
		}
		return a / b, nil
	default:
		return 0, errors.New("operador inválido")
	}
}
