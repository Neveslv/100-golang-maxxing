package referencia

import "sync"

type MapaSeguro struct {
	mu    sync.RWMutex
	dados map[string]int
}

func NovoMapaSeguro() *MapaSeguro {
	return &MapaSeguro{dados: make(map[string]int)}
}

func (m *MapaSeguro) Definir(chave string, valor int) {
	m.mu.Lock()
	m.dados[chave] = valor
	m.mu.Unlock()
}

func (m *MapaSeguro) Obter(chave string) (int, bool) {
	m.mu.RLock()
	valor, existe := m.dados[chave]
	m.mu.RUnlock()
	return valor, existe
}
