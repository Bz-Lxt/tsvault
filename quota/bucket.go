package quota

import "sync"

// Bucket is a small token-bucket rate limiter used to reject writes that
// exceed a sustained ingest rate, so a misbehaving client cannot starve the
// WAL fsync loop.
type Bucket struct {
	mu       sync.Mutex
	capacity float64
	tokens   float64
	rate     float64 // tokens per second
	lastNS   int64
	started  bool
}

func NewBucket(rate, capacity float64) *Bucket {
	if rate <= 0 {
		rate = 1
	}
	if capacity <= 0 {
		capacity = rate
	}
	return &Bucket{rate: rate, capacity: capacity, tokens: capacity}
}

// Allow tries to consume one token, returning false if the bucket is empty.
// nowNS is a unix-nanosecond timestamp supplied by the caller for determinism.
func (b *Bucket) Allow(nowNS int64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill(nowNS)
	if b.tokens >= 1 {
		b.tokens--
		return true
	}
	return false
}

func (b *Bucket) Tokens() float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.tokens
}

func (b *Bucket) Refill(nowNS int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill(nowNS)
}

// refill is the shared rate-accumulation path. The first call seeds the
// timestamp reference without awarding tokens; later calls accrue based on
// elapsed wall time.
func (b *Bucket) refill(nowNS int64) {
	if !b.started {
		b.lastNS = nowNS
		b.started = true
		return
	}
	elapsed := float64(nowNS-b.lastNS) / 1e9
	if elapsed > 0 {
		b.tokens += elapsed * b.rate
		if b.tokens > b.capacity {
			b.tokens = b.capacity
		}
		b.lastNS = nowNS
	}
}
