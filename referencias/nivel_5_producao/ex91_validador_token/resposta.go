package referencia

import "net/http"

func ValidarToken(r *http.Request, esperado string) bool {
	return esperado != "" && r.Header.Get("Authorization") == "Bearer "+esperado
}

func MiddlewareToken(proximo http.Handler, esperado string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !ValidarToken(r, esperado) {
			http.Error(w, "não autorizado", http.StatusUnauthorized)
			return
		}
		proximo.ServeHTTP(w, r)
	})
}
