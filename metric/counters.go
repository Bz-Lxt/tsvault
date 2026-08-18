package metric

import "sync"

// Counters is a thread-safe named counter store. The engine bumps counters on
// every write/rollup/expire/restore and the ops page renders the snapshot.
type Counters struct {
	mu sync.Mutex
	m  map[string]int64
}

func New() *Counters { return &Counters{m: map[string]int64{}} }

func (c *Counters) Add(name string, n int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[name] += n
}

func (c *Counters) Inc(name string) { c.Add(name, 1) }

func (c *Counters) Get(name string) int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.m[name]
}

func (c *Counters) Snapshot() map[string]int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]int64, len(c.m))
	for k, v := range c.m {
		out[k] = v
	}
	return out
}

func (c *Counters) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m = map[string]int64{}
}

func (c *Counters) Names() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]string, 0, len(c.m))
	for k := range c.m {
		out = append(out, k)
	}
	return out
}

// SnapshotOf is a free-function helper for packages that hold a *Counters but
// do not want to depend on its method set for a one-shot read.
func SnapshotOf(c *Counters) map[string]int64 {
	if c == nil {
		return nil
	}
	return c.Snapshot()
}
