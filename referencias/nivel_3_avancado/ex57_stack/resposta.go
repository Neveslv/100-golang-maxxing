package referencia

import "errors"

type Stack struct {
	valores []int
}

func NovaStack() *Stack {
	return &Stack{}
}

func (s *Stack) Push(valor int) {
	s.valores = append(s.valores, valor)
}

func (s *Stack) Pop() (int, error) {
	if len(s.valores) == 0 {
		return 0, errors.New("pilha vazia")
	}
	ultimo := len(s.valores) - 1
	valor := s.valores[ultimo]
	s.valores = s.valores[:ultimo]
	return valor, nil
}

func (s *Stack) Len() int {
	return len(s.valores)
}
