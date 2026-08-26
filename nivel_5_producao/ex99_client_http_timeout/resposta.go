package main

import (
	"net/http"
	"time"
)

func NovoClienteHTTP() *http.Client {
	return &http.Client{Timeout: 500 * time.Millisecond}
}
