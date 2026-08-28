package referencia

func ExecutarAteSinal(parar <-chan struct{}) <-chan int {
	valores := make(chan int)
	go func() {
		defer close(valores)
		for numero := 0; ; numero++ {
			select {
			case <-parar:
				return
			case valores <- numero:
			}
		}
	}()
	return valores
}
