package referencia

import "sync"

type Barreira struct {
	total    int
	chegadas int
	mu       sync.Mutex
	cond     *sync.Cond
}

func NovaBarreira(total int) *Barreira {
	if total < 1 {
		total = 1
	}
	barreira := &Barreira{total: total}
	barreira.cond = sync.NewCond(&barreira.mu)
	return barreira
}

func (b *Barreira) Aguardar() {
	b.mu.Lock()
	b.chegadas++
	if b.chegadas >= b.total {
		b.cond.Broadcast()
		b.mu.Unlock()
		return
	}
	for b.chegadas < b.total {
		b.cond.Wait()
	}
	b.mu.Unlock()
}
