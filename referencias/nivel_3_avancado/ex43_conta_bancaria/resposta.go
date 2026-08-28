package referencia

import "errors"

type ContaBancaria struct {
	Saldo float64
}

func (c *ContaBancaria) Depositar(valor float64) error {
	if c == nil || valor <= 0 {
		return errors.New("depósito inválido")
	}
	c.Saldo += valor
	return nil
}

func (c *ContaBancaria) Sacar(valor float64) error {
	if c == nil || valor <= 0 {
		return errors.New("saque inválido")
	}
	if valor > c.Saldo {
		return errors.New("saldo insuficiente")
	}
	c.Saldo -= valor
	return nil
}
