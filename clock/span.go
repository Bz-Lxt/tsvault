package clock

import "time"

// Span is a half-open [Start, End) interval over unix seconds. It is the
// value type Query and Rollup pass around instead of two bare int64s.
type Span struct {
	Start int64
	End   int64
}

// NewSpan builds a span, swapping inverted bounds.
func NewSpan(start, end int64) Span {
	if end < start {
		start, end = end, start
	}
	return Span{Start: start, End: end}
}

// Width returns the covered seconds.
func (s Span) Width() int64 {
	if s.End <= s.Start {
		return 0
	}
	return s.End - s.Start
}

// Contains reports whether ts falls in [Start, End).
func (s Span) Contains(ts int64) bool {
	if ts < s.Start {
		return false
	}
	if s.End > 0 && ts >= s.End {
		return false
	}
	return true
}

// Overlap reports whether two spans intersect.
func (s Span) Overlap(o Span) bool {
	return s.Start < o.End && o.Start < s.End
}

// Align snaps both bounds to step boundaries.
func (s Span) Align(step int) Span {
	if step <= 0 {
		return s
	}
	s.Start = AlignFloor(time.Unix(s.Start, 0), step).Unix()
	if s.End > 0 {
		s.End = AlignCeil(time.Unix(s.End, 0), step).Unix()
	}
	return s
}

// Split divides the span into n roughly equal sub-spans. n <= 1 returns the
// span itself.
func (s Span) Split(n int) []Span {
	if n <= 1 {
		return []Span{s}
	}
	width := s.Width() / int64(n)
	if width <= 0 {
		return []Span{s}
	}
	out := make([]Span, 0, n)
	cur := s.Start
	for i := 0; i < n; i++ {
		end := cur + width
		if i == n-1 {
			end = s.End
		}
		out = append(out, Span{Start: cur, End: end})
		cur = end
	}
	return out
}

// Merge returns the smallest span covering both inputs.
func (s Span) Merge(o Span) Span {
	out := s
	if o.Start < out.Start {
		out.Start = o.Start
	}
	if o.End > out.End {
		out.End = o.End
	}
	return out
}

// Empty reports whether the span covers zero seconds.
func (s Span) Empty() bool { return s.Width() == 0 }
