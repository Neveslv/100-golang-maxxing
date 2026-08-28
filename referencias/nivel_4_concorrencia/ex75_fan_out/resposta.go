package referencia

import "sync"

func FanOut(tarefas []int, quantidade int) []int {
	if quantidade < 1 {
		quantidade = 1
	}
	resultados := make([]int, len(tarefas))
	type fanOutTask struct {
		indice int
		valor  int
	}
	canal := make(chan fanOutTask)
	var wg sync.WaitGroup
	for i := 0; i < quantidade; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for tarefa := range canal {
				resultados[tarefa.indice] = tarefa.valor * 2
			}
		}()
	}
	go func() {
		for indice, valor := range tarefas {
			canal <- fanOutTask{indice: indice, valor: valor}
		}
		close(canal)
	}()
	wg.Wait()
	return resultados
}
