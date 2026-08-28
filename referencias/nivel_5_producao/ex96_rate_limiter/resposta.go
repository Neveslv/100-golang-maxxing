package referencia

import (
	"sync"
	"time"
)

type RateLimiter struct {
	mu       sync.Mutex
	limite   int
	inicio   time.Time
	contagem int
}

func NovoRateLimiter(limite int) *RateLimiter {
	return &RateLimiter{limite: limite, inicio: time.Now()}
}

func (r *RateLimiter) Permitir() bool {
	if r == nil || r.limite <= 0 {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	agora := time.Now()
	if agora.Sub(r.inicio) >= time.Second {
		r.inicio = agora
		r.contagem = 0
	}
	if r.contagem >= r.limite {
		return false
	}
	r.contagem++
	return true
}
