package window

import "github.com/Bz-Lxt/tsvault/types"

// Quantize aligns every point's timestamp down to a multiple of step and
// returns the resulting (window, count) distribution. It is the histogram the
// rollup planner consults to pick a window that yields a target block count.
func Quantize(points []types.Point, step int) map[int64]int {
	if step <= 0 {
		step = 60
	}
	out := map[int64]int{}
	for _, p := range points {
		w := floorWindow(p.Ts, step)
		out[w]++
	}
	return out
}

// SuggestWindow returns a step multiple that yields approximately target
// blocks across the observed timestamp extent. It scans candidate windows in
// a geometric series and picks the first that meets the target.
func SuggestWindow(points []types.Point, target int) int {
	if len(points) == 0 || target <= 0 {
		return 60
	}
	lo, hi := points[0].Ts, points[0].Ts
	for _, p := range points[1:] {
		if p.Ts < lo {
			lo = p.Ts
		}
		if p.Ts > hi {
			hi = p.Ts
		}
	}
	span := hi - lo
	if span <= 0 {
		return 60
	}
	want := span / int64(target)
	if want < 1 {
		want = 1
	}
	// round want up to a "nice" step: 1, 5, 10, 15, 30, 60, 300, ...
	for _, n := range []int64{1, 5, 10, 15, 30, 60, 120, 300, 600, 1800, 3600} {
		if n >= want {
			return int(n)
		}
	}
	return int(want)
}

// Bucketize re-bins an already-downsampled bucket slice onto a coarser step.
// Each output bucket aggregates the input buckets whose start falls in the
// wider window.
func Bucketize(buckets []types.Bucket, step int) []types.Bucket {
	if step <= 0 {
		return buckets
	}
	out := []types.Bucket{}
	index := map[int64]int{}
	for _, b := range buckets {
		w := floorWindow(b.Start, step)
		idx, ok := index[w]
		if !ok {
			idx = len(out)
			out = append(out, types.Bucket{Start: w, End: w + int64(step)})
			index[w] = idx
		}
		cur := out[idx]
		if cur.Count == 0 {
			cur.Min = b.Min
			cur.Max = b.Max
			cur.First = b.First
		}
		cur.Count += b.Count
		cur.Sum += b.Sum
		if b.Max > cur.Max {
			cur.Max = b.Max
		}
		if b.Min < cur.Min {
			cur.Min = b.Min
		}
		cur.Last = b.Last
		out[idx] = cur
	}
	return out
}

// GapSeries returns the (start, end) of the largest run of empty buckets in a
// downsampled series, which the ops page renders as a "data gap" warning.
func GapSeries(buckets []types.Bucket) (int64, int64) {
	var gapStart, gapEnd int64
	var best int64
	curStart := int64(-1)
	curLen := int64(0)
	for _, b := range buckets {
		if b.Count == 0 {
			if curStart < 0 {
				curStart = b.Start
			}
			curLen += b.End - b.Start
		} else {
			if curLen > best {
				best = curLen
				gapStart = curStart
				gapEnd = curStart + curLen
			}
			curStart = -1
			curLen = 0
		}
	}
	if curLen > best {
		gapStart = curStart
		gapEnd = curStart + curLen
	}
	return gapStart, gapEnd
}

// Density reports the fraction of non-empty buckets.
func Density(buckets []types.Bucket) float64 {
	if len(buckets) == 0 {
		return 0
	}
	var n int
	for _, b := range buckets {
		if b.Count > 0 {
			n++
		}
	}
	return float64(n) / float64(len(buckets))
}

// SampleCount returns the total point count across buckets.
func SampleCount(buckets []types.Bucket) int {
	var n int
	for _, b := range buckets {
		n += b.Count
	}
	return n
}

// FirstNonEmpty returns the first bucket with at least one sample.
func FirstNonEmpty(buckets []types.Bucket) (types.Bucket, bool) {
	for _, b := range buckets {
		if b.Count > 0 {
			return b, true
		}
	}
	return types.Bucket{}, false
}

// LastNonEmpty returns the last bucket with at least one sample.
func LastNonEmpty(buckets []types.Bucket) (types.Bucket, bool) {
	for i := len(buckets) - 1; i >= 0; i-- {
		if buckets[i].Count > 0 {
			return buckets[i], true
		}
	}
	return types.Bucket{}, false
}
