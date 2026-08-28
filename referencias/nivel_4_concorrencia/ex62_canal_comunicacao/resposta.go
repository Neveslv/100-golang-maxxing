package referencia

func EnviarMensagem(mensagem string) <-chan string {
	canal := make(chan string, 1)
	go func() {
		defer close(canal)
		canal <- mensagem
	}()
	return canal
}
