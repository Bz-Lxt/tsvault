package types

// Point is a single time-series sample: a value observed at a unix-second
// timestamp for a named series. Points are immutable once written.
type Point struct {
	Series string  `json:"series"`
	Ts     int64   `json:"ts"`
	Value  float64 `json:"value"`
	Tag    string  `json:"tag,omitempty"`
}

// ClonePoint returns a value copy of p.
func ClonePoint(p Point) Point { return p }

// ClonePoints returns a value copy of the slice so callers cannot mutate the
// engine's internal buffer through the returned slice.
func ClonePoints(ps []Point) []Point {
	if len(ps) == 0 {
		return nil
	}
	out := make([]Point, len(ps))
	copy(out, ps)
	return out
}

// PointLess reports whether a sorts before b by (Ts, Tag).
func PointLess(a, b Point) bool {
	if a.Ts != b.Ts {
		return a.Ts < b.Ts
	}
	return a.Tag < b.Tag
}

// SortPoints orders points ascending by timestamp then tag using a simple
// insertion sort. The slices passed to Write are small; keeping the sort
// branch-free and allocation-light matters more than asymptotic speed.
func SortPoints(ps []Point) {
	for i := 1; i < len(ps); i++ {
		for j := i; j > 0 && PointLess(ps[j], ps[j-1]); j-- {
			ps[j], ps[j-1] = ps[j-1], ps[j]
		}
	}
}

// PointInRange reports whether ts falls in the half-open [start, end).
func PointInRange(ts, start, end int64) bool {
	if ts < start {
		return false
	}
	if end > 0 && ts >= end {
		return false
	}
	return true
}
