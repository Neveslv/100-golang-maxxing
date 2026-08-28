package referencia

import "fmt"

type Notificador interface {
	Enviar(mensagem string) string
}

type SMS struct {
	Numero string
}

func (s SMS) Enviar(mensagem string) string {
	return fmt.Sprintf("SMS para %s: %s", s.Numero, mensagem)
}

type Email struct {
	Endereco string
}

func (e Email) Enviar(mensagem string) string {
	return fmt.Sprintf("Email para %s: %s", e.Endereco, mensagem)
}

func EnviarNotificacao(notificador Notificador, mensagem string) string {
	if notificador == nil {
		return ""
	}
	return notificador.Enviar(mensagem)
}
