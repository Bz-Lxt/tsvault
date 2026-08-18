package window

import "github.com/Bz-Lxt/tsvault/types"

// Sliding groups points into overlapping windows of size step advancing by
// hop. Each output bucket covers [w, w+step) and aggregates points in that
// half-open interval. hop < step yields overlapping buckets.
func Sliding(points []types.Point, start, step, hop int) []types.Bucket {
	if step <= 0 {
		step = 60
	}
	if hop <= 0 {
		hop = step
	}
	if len(points) == 0 {
		return nil
	}
	// Order points by timestamp for a single linear sweep.
	sorted := make([]types.Point, len(points))
	copy(sorted, points)
	types.SortPoints(sorted)
	out := []types.Bucket{}
	w := floorWindow(int64(start), step)
	end := sorted[len(sorted)-1].Ts
	for w <= end {
		b := types.Bucket{Start: w, End: w + int64(step)}
		for _, p := range sorted {
			if p.Ts < w {
				continue
			}
			if p.Ts >= w+int64(step) {
				break
			}
			b = foldInto(b, p)
		}
		out = append(out, b)
		w += int64(hop)
	}
	return out
}

// Overlap reports whether two windows [a0,a1) and [b0,b1) intersect.
func Overlap(a0, a1, b0, b1 int64) bool {
	return a0 < b1 && b0 < a1
}

// Cover reports whether [start,end) is fully covered by the union of buckets.
// Buckets are expected sorted by start; gaps between consecutive buckets make
// the cover false.
func Cover(buckets []types.Bucket, start, end int64) bool {
	if len(buckets) == 0 {
		return false
	}
	if buckets[0].Start > start {
		return false
	}
	cursor := start
	for _, b := range buckets {
		if b.Start > cursor {
			return false
		}
		if b.End > cursor {
			cursor = b.End
		}
		if cursor >= end {
			return true
		}
	}
	return cursor >= end
}
