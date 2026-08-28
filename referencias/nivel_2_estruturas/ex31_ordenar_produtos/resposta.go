package referencia

import "sort"

type Produto struct {
	Nome  string
	Preco float64
}

func OrdenarProdutos(produtos []Produto) []Produto {
	resultado := append([]Produto(nil), produtos...)
	sort.Slice(resultado, func(i, j int) bool {
		return resultado[i].Preco < resultado[j].Preco
	})
	return resultado
}
