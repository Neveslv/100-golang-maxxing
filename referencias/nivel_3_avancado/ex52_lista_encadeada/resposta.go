package referencia

type Node struct {
	Valor   int
	Proximo *Node
}

type Lista struct {
	Inicio *Node
}

func (l *Lista) Adicionar(valor int) {
	novo := &Node{Valor: valor}
	if l.Inicio == nil {
		l.Inicio = novo
		return
	}
	ultimo := l.Inicio
	for ultimo.Proximo != nil {
		ultimo = ultimo.Proximo
	}
	ultimo.Proximo = novo
}

func (l *Lista) Valores() []int {
	valores := make([]int, 0)
	for atual := l.Inicio; atual != nil; atual = atual.Proximo {
		valores = append(valores, atual.Valor)
	}
	return valores
}
