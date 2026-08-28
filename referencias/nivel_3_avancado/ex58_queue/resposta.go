package referencia

import "errors"

type Queue struct {
	valores []int
}

func NovaQueue() *Queue {
	return &Queue{}
}

func (q *Queue) Enqueue(valor int) {
	q.valores = append(q.valores, valor)
}

func (q *Queue) Dequeue() (int, error) {
	if len(q.valores) == 0 {
		return 0, errors.New("fila vazia")
	}
	valor := q.valores[0]
	q.valores = q.valores[1:]
	return valor, nil
}

func (q *Queue) Len() int {
	return len(q.valores)
}
