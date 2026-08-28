package referencia

import (
	"fmt"
	"net/http"
	"strings"
)

func SaudacaoHandler(w http.ResponseWriter, r *http.Request) {
	nome := strings.TrimSpace(r.URL.Query().Get("nome"))
	if nome == "" {
		nome = "visitante"
	}
	fmt.Fprintf(w, "Olá, %s!", nome)
}

func NovoServidorSaudacao() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/saudacao", SaudacaoHandler)
	return mux
}
