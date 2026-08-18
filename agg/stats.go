package agg

import (
	"math"
	"sort"

	"github.com/Bz-Lxt/tsvault/types"
)

// Percentile returns the p-th percentile of the point values, with linear
// interpolation. p is clamped to [0,100].
func Percentile(points []types.Point, p float64) float64 {
	if len(points) == 0 {
		return 0
	}
	if p < 0 {
		p = 0
	}
	if p > 100 {
		p = 100
	}
	vals := make([]float64, len(points))
	for i, pt := range points {
		vals[i] = pt.Value
	}
	sort.Float64s(vals)
	if len(vals) == 1 {
		return vals[0]
	}
	rank := p / 100 * float64(len(vals)-1)
	lo := int(math.Floor(rank))
	hi := int(math.Ceil(rank))
	if lo == hi {
		return vals[lo]
	}
	frac := rank - float64(lo)
	return vals[lo] + (vals[hi]-vals[lo])*frac
}

// Median returns the 50th percentile.
func Median(points []types.Point) float64 { return Percentile(points, 50) }

// StdDev returns the population standard deviation of the values.
func StdDev(points []types.Point) float64 {
	if len(points) == 0 {
		return 0
	}
	var sum, sumSq float64
	for _, p := range points {
		sum += p.Value
		sumSq += p.Value * p.Value
	}
	n := float64(len(points))
	mean := sum / n
	variance := sumSq/n - mean*mean
	if variance < 0 {
		return 0
	}
	return math.Sqrt(variance)
}

// Mean returns the arithmetic mean of the values.
func Mean(points []types.Point) float64 {
	if len(points) == 0 {
		return 0
	}
	var sum float64
	for _, p := range points {
		sum += p.Value
	}
	return sum / float64(len(points))
}

// Rate computes the per-second rate of change between the first and last
// samples, guarding against zero or negative spans.
func Rate(points []types.Point) float64 {
	if len(points) < 2 {
		return 0
	}
	types.SortPoints(points)
	first := points[0]
	last := points[len(points)-1]
	span := last.Ts - first.Ts
	if span <= 0 {
		return 0
	}
	return (last.Value - first.Value) / float64(span)
}

// LinearInterpolate returns the estimated value at targetTs using linear
// interpolation between the nearest surrounding samples. It assumes points are
// sorted ascending by timestamp.
func LinearInterpolate(points []types.Point, targetTs int64) float64 {
	if len(points) == 0 {
		return 0
	}
	if len(points) == 1 || targetTs <= points[0].Ts {
		return points[0].Value
	}
	if targetTs >= points[len(points)-1].Ts {
		return points[len(points)-1].Value
	}
	for i := 1; i < len(points); i++ {
		if points[i].Ts >= targetTs {
			a := points[i-1]
			b := points[i]
			span := b.Ts - a.Ts
			if span <= 0 {
				return b.Value
			}
			frac := float64(targetTs-a.Ts) / float64(span)
			return a.Value + (b.Value-a.Value)*frac
		}
	}
	return points[len(points)-1].Value
}

// Resample converts an irregular point stream into a fixed-cadence stream by
// linear interpolation at every step-second boundary in [start,end).
func Resample(points []types.Point, start, end, step int) []types.Point {
	if step <= 0 || end <= start {
		return nil
	}
	types.SortPoints(points)
	out := make([]types.Point, 0, (end-start)/step+1)
	for ts := start; ts < end; ts += step {
		out = append(out, types.Point{Ts: int64(ts), Value: LinearInterpolate(points, int64(ts))})
	}
	return out
}

// Histogram bins the point values into count buckets spanning [lo, hi]. Each
// bin counts the values that fall in its half-open interval.
func Histogram(points []types.Point, lo, hi float64, count int) []int {
	if count <= 0 {
		count = 10
	}
	if hi <= lo {
		return make([]int, count)
	}
	bins := make([]int, count)
	width := (hi - lo) / float64(count)
	if width <= 0 {
		return bins
	}
	for _, p := range points {
		if p.Value < lo || p.Value >= hi {
			continue
		}
		idx := int((p.Value - lo) / width)
		if idx >= count {
			idx = count - 1
		}
		bins[idx]++
	}
	return bins
}
