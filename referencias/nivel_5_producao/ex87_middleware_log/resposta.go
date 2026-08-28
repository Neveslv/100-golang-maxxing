package referencia

import (
	"fmt"
	"net/http"
	"time"
)

func MiddlewareLog(proximo http.Handler, registrar func(string)) http.Handler {
	if registrar == nil {
		registrar = func(string) {}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		proximo.ServeHTTP(w, r)
		registrar(fmt.Sprintf("%s %s %s", r.Method, r.URL.Path, time.Since(inicio)))
	})
}
