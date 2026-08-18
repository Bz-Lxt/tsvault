package clock

import (
	"sync"
	"time"
)

// Offset is the GMT+8 offset used for Beijing time.
const Offset = 8 * time.Hour

// Clock abstracts the source of business time so tests can inject a
// deterministic clock. Production code uses Beijing, which always reports
// Asia/Shanghai wall-clock time truncated to the second.
type Clock interface {
	Now() time.Time
}

// Beijing reports the current wall-clock time in the Asia/Shanghai zone.
type Beijing struct{}

func (Beijing) Now() time.Time {
	return time.Now().In(time.FixedZone("CST", int(Offset.Seconds()))).Truncate(time.Second)
}

// Fixed returns the same instant on every call. Useful for deterministic tests.
type Fixed struct {
	T time.Time
}

func (f Fixed) Now() time.Time { return f.T }

// Step advances a virtual clock by a fixed duration on every Now call.
// The sequence is monotonic and safe for concurrent use.
type Step struct {
	mu   sync.Mutex
	next time.Time
	step time.Duration
}

// NewStep builds a stepping clock that starts at start and advances by step
// on every call. A non-positive step defaults to one second.
func NewStep(start time.Time, step time.Duration) *Step {
	if step <= 0 {
		step = time.Second
	}
	return &Step{next: start, step: step}
}

func (s *Step) Now() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.next
	s.next = s.next.Add(s.step)
	return cur
}

// Manual is an injectable clock whose value can be advanced explicitly by the
// test harness via Advance and read via Now.
type Manual struct {
	mu sync.Mutex
	t  time.Time
}

func NewManual(start time.Time) *Manual { return &Manual{t: start} }

func (m *Manual) Now() time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.t
}

func (m *Manual) Set(t time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.t = t
}

func (m *Manual) Advance(d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.t = m.t.Add(d)
}
