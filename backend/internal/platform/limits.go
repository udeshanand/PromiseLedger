package platform

import (
	"sync"
	"time"
)

// One bucket per API process keeps the edge bound independent of proxy headers.
type requestBudget struct {
	mu        sync.Mutex
	updated   time.Time
	available float64
}

func (b *requestBudget) take(now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	const burst, refill = 48, 24
	if now.After(b.updated) {
		b.available = min(burst, b.available+now.Sub(b.updated).Seconds()*refill)
		b.updated = now
	}
	if b.available < 1 {
		return false
	}
	b.available--
	return true
}
