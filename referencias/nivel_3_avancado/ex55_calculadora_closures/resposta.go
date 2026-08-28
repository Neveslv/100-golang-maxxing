package referencia

import "errors"

func CriarOperacao(operador rune) (func(float64, float64) float64, error) {
	switch operador {
	case '+':
		return func(a, b float64) float64 { return a + b }, nil
	case '-':
		return func(a, b float64) float64 { return a - b }, nil
	case '*':
		return func(a, b float64) float64 { return a * b }, nil
	case '/':
		return func(a, b float64) float64 {
			if b == 0 {
				return 0
			}
			return a / b
		}, nil
	default:
		return nil, errors.New("operador inválido")
	}
}
