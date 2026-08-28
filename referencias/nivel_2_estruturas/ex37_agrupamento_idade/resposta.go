package referencia

type Pessoa struct {
	Nome  string
	Idade int
}

func AgruparPorFaixa(pessoas []Pessoa) map[string][]Pessoa {
	grupos := map[string][]Pessoa{"0-17": {}, "18-59": {}, "60+": {}}
	for _, pessoa := range pessoas {
		faixa := "60+"
		if pessoa.Idade < 18 {
			faixa = "0-17"
		} else if pessoa.Idade < 60 {
			faixa = "18-59"
		}
		grupos[faixa] = append(grupos[faixa], pessoa)
	}
	return grupos
}
