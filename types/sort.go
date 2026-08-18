package types

import "sort"

// ByTs sorts points by timestamp.
type ByTs []Point

func (s ByTs) Len() int           { return len(s) }
func (s ByTs) Less(i, j int) bool { return s[i].Ts < s[j].Ts }
func (s ByTs) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }

// ByValue sorts points by value.
type ByValue []Point

func (s ByValue) Len() int           { return len(s) }
func (s ByValue) Less(i, j int) bool { return s[i].Value < s[j].Value }
func (s ByValue) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }

// SortByTs is the sort.Sort wrapper for ByTs.
func SortByTs(ps []Point) { sort.Sort(ByTs(ps)) }

// SortByValue is the sort.Sort wrapper for ByValue.
func SortByValue(ps []Point) { sort.Sort(ByValue(ps)) }

// Values extracts the value slice.
func Values(ps []Point) []float64 {
	out := make([]float64, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.Value)
	}
	return out
}

// Timestamps extracts the timestamp slice.
func Timestamps(ps []Point) []int64 {
	out := make([]int64, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.Ts)
	}
	return out
}

// Min returns the smallest value.
func MinValue(ps []Point) float64 {
	if len(ps) == 0 {
		return 0
	}
	m := ps[0].Value
	for _, p := range ps[1:] {
		if p.Value < m {
			m = p.Value
		}
	}
	return m
}

// Max returns the largest value.
func MaxValue(ps []Point) float64 {
	if len(ps) == 0 {
		return 0
	}
	m := ps[0].Value
	for _, p := range ps[1:] {
		if p.Value > m {
			m = p.Value
		}
	}
	return m
}

// Sum returns the value total.
func SumValue(ps []Point) float64 {
	var s float64
	for _, p := range ps {
		s += p.Value
	}
	return s
}

// MeanValue returns the average value.
func MeanValue(ps []Point) float64 {
	if len(ps) == 0 {
		return 0
	}
	return SumValue(ps) / float64(len(ps))
}

// DedupByTs keeps the first point for each timestamp, preserving order.
func DedupByTs(ps []Point) []Point {
	seen := map[int64]bool{}
	out := make([]Point, 0, len(ps))
	for _, p := range ps {
		if seen[p.Ts] {
			continue
		}
		seen[p.Ts] = true
		out = append(out, p)
	}
	return out
}

// FilterTag returns points matching a tag (exact).
func FilterTag(ps []Point, tag string) []Point {
	out := make([]Point, 0, len(ps))
	for _, p := range ps {
		if p.Tag == tag {
			out = append(out, p)
		}
	}
	return out
}

// ClampSeriesName returns name trimmed and lowercased.
func ClampSeriesName(name string) string {
	return NormalizeSeries(Series{Name: name}).Name
}
