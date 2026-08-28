package referencia

import (
	"fmt"
	"net/http"
)

func PingHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/ping" {
		http.NotFound(w, r)
		return
	}
	fmt.Fprint(w, "pong")
}

func NovoServidorPing() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/ping", PingHandler)
	return mux
}
