package referencia

import "context"

func TrabalharComContexto(ctx context.Context, passos int) <-chan int {
	resultado := make(chan int)
	go func() {
		defer close(resultado)
		for passo := 0; passo < passos; passo++ {
			select {
			case <-ctx.Done():
				return
			case resultado <- passo:
			}
		}
	}()
	return resultado
}
