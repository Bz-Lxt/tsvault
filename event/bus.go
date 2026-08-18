package event

import "sync"

// Event is one observable engine action surfaced to the ops page.
type Event struct {
	Kind  string
	ID    string
	Note  string
	Stamp string
}

// Bus is a bounded ring buffer of recent events.
type Bus struct {
	mu   sync.Mutex
	cap  int
	buf  []Event
	head int
	full bool
}

func New(cap int) *Bus {
	if cap < 4 {
		cap = 64
	}
	return &Bus{cap: cap, buf: make([]Event, 0, cap)}
}

func (b *Bus) Publish(ev Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.full && len(b.buf) < b.cap {
		b.buf = append(b.buf, ev)
		return
	}
	b.full = true
	b.buf[b.head] = ev
	b.head = (b.head + 1) % b.cap
}

// List returns the events in publish order.
func (b *Bus) List() []Event {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.full {
		out := make([]Event, len(b.buf))
		copy(out, b.buf)
		return out
	}
	out := make([]Event, 0, b.cap)
	out = append(out, b.buf[b.head:]...)
	out = append(out, b.buf[:b.head]...)
	return out
}

func (b *Bus) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.full {
		return b.cap
	}
	return len(b.buf)
}

func (b *Bus) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.buf = b.buf[:0]
	b.head = 0
	b.full = false
}
