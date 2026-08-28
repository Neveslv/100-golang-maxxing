package referencia

import (
	"os"
	"strings"
)

func EscreverTarefas(caminho string, tarefas []string) error {
	conteudo := strings.Join(tarefas, "\n")
	return os.WriteFile(caminho, []byte(conteudo), 0o644)
}
