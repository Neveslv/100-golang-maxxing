package referencia

import "sync"

type Inicializador struct {
	once              sync.Once
	ValorInicializado int
}

func (i *Inicializador) Inicializar(fn func() int) {
	if i == nil || fn == nil {
		return
	}
	i.once.Do(func() {
		i.ValorInicializado = fn()
	})
}
