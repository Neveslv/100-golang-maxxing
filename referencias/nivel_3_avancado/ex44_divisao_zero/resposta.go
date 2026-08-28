package referencia

import "errors"

type ErroDivisaoZero struct{}

func (ErroDivisaoZero) Error() string {
	return "divisão por zero"
}

func Dividir(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErroDivisaoZero{}
	}
	return a / b, nil
}

var _ error = ErroDivisaoZero{}
var _ = errors.Is
