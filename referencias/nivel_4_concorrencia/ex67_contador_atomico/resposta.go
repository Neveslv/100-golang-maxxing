package referencia

import "sync/atomic"

type ContadorAtomico struct {
	valor int64
}

func (c *ContadorAtomico) Incrementar() {
	atomic.AddInt64(&c.valor, 1)
}

func (c *ContadorAtomico) Valor() int64 {
	return atomic.LoadInt64(&c.valor)
}
