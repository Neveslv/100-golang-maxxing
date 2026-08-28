package referencia

import "time"

type ErroPrazoExcedido struct{}

func (ErroPrazoExcedido) Error() string {
	return "Prazo Excedido"
}

func ExecutarComPrazo(duracao, prazo time.Duration) error {
	if duracao > prazo {
		return ErroPrazoExcedido{}
	}
	return nil
}
