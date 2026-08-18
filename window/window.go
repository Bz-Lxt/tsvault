package window

import "github.com/Bz-Lxt/tsvault/types"

// Tumbling assigns each point to a fixed-size tumbling window. A point at
// timestamp ts lands in window [floor(ts/step)*step, ...+step). The result
// is ordered by start.
func Tumbling(points []types.Point, start, end, step int) []types.Bucket {
	if step <= 0 {
		step = 60
	}
	buckets := []types.Bucket{}
	index := map[int64]int{}
	for _, p := range points {
		if !types.PointInRange(p.Ts, int64(start), int64(end)) {
			continue
		}
		w := floorWindow(p.Ts, step)
		idx, ok := index[w]
		if !ok {
			idx = len(buckets)
			buckets = append(buckets, types.Bucket{Start: w, End: w + int64(step)})
			index[w] = idx
		}
		buckets[idx] = foldInto(buckets[idx], p)
	}
	return buckets
}

func floorWindow(ts int64, step int) int64 {
	if step <= 0 {
		step = 60
	}
	w := ts / int64(step) * int64(step)
	if ts < 0 && ts%int64(step) != 0 {
		w -= int64(step)
	}
	return w
}

func foldInto(b types.Bucket, p types.Point) types.Bucket {
	if b.Count == 0 {
		b.Min = p.Value
		b.Max = p.Value
		b.First = p.Value
		b.Sum = 0
	}
	b.Count++
	b.Sum += p.Value
	if p.Value < b.Min {
		b.Min = p.Value
	}
	if p.Value > b.Max {
		b.Max = p.Value
	}
	b.Last = p.Value
	return b
}

// BucketsForRange pre-builds empty buckets covering [start,end) at step. Query
// fills them so the result always reflects the full requested range even when
// some windows received no samples.
func BucketsForRange(start, end, step int) []types.Bucket {
	if step <= 0 {
		step = 60
	}
	if end <= start {
		return nil
	}
	// align start down to the nearest step boundary so windows are stable.
	first := floorWindow(int64(start), step)
	last := floorWindow(int64(end)-1, step)
	out := make([]types.Bucket, 0, (last-first)/int64(step)+1)
	for w := first; w <= last; w += int64(step) {
		out = append(out, types.Bucket{Start: w, End: w + int64(step)})
	}
	return out
}

// FillSparse overlays sampled buckets over the pre-built range buckets so empty
// windows survive as zero-count entries.
func FillSparse(rangeBuckets, sampled []types.Bucket) []types.Bucket {
	index := map[int64]int{}
	for i, b := range sampled {
		index[b.Start] = i
	}
	out := make([]types.Bucket, len(rangeBuckets))
	for i, b := range rangeBuckets {
		if idx, ok := index[b.Start]; ok {
			out[i] = sampled[idx]
		} else {
			out[i] = b
		}
	}
	return out
}
