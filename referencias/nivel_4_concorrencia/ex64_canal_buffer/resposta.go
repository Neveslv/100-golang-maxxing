package referencia

func ProcessarFila(tarefas []int) []int {
	fila := make(chan int, len(tarefas))
	for _, tarefa := range tarefas {
		fila <- tarefa
	}
	close(fila)
	resultado := make([]int, 0, len(tarefas))
	for tarefa := range fila {
		resultado = append(resultado, tarefa*2)
	}
	return resultado
}
