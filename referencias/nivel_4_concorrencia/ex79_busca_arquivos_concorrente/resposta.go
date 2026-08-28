package referencia

import (
	"os"
	"sort"
	"strings"
	"sync"
)

func BuscarTermoArquivos(caminhos []string, termo string) []string {
	resultados := make(chan string, len(caminhos))
	var wg sync.WaitGroup
	for _, caminho := range caminhos {
		caminho := caminho
		wg.Add(1)
		go func() {
			defer wg.Done()
			conteudo, err := os.ReadFile(caminho)
			if err == nil && strings.Contains(string(conteudo), termo) {
				resultados <- caminho
			}
		}()
	}
	go func() {
		wg.Wait()
		close(resultados)
	}()
	var encontrados []string
	for caminho := range resultados {
		encontrados = append(encontrados, caminho)
	}
	sort.Strings(encontrados)
	return encontrados
}
