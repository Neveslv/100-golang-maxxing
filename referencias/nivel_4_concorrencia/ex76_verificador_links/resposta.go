package referencia

import (
	"io"
	"net/http"
	"sync"
)

func VerificarLinks(urls []string, client *http.Client) map[string]int {
	if client == nil {
		client = http.DefaultClient
	}
	resultado := make(map[string]int, len(urls))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, url := range urls {
		url := url
		wg.Add(1)
		go func() {
			defer wg.Done()
			status := 0
			resposta, err := client.Get(url)
			if err == nil {
				status = resposta.StatusCode
				_, _ = io.Copy(io.Discard, resposta.Body)
				resposta.Body.Close()
			}
			mu.Lock()
			resultado[url] = status
			mu.Unlock()
		}()
	}
	wg.Wait()
	return resultado
}
