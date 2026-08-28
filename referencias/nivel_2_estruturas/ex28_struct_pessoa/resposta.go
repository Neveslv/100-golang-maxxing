package referencia

type Pessoa struct {
	Nome  string
	Idade int
}

func (p Pessoa) EhMaiorDeIdade() bool {
	return p.Idade >= 18
}
