package referencia

import (
	"errors"
	"time"
)

func AguardarComTimeout(canal <-chan string, timeout time.Duration) (string, error) {
	select {
	case valor, ok := <-canal:
		if !ok {
			return "", errors.New("canal fechado")
		}
		return valor, nil
	case <-time.After(timeout):
		return "", errors.New("timeout")
	}
}
