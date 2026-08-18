package agg

import "github.com/Bz-Lxt/tsvault/types"

// Downsample reduces a raw point stream over [start,end) into step-sized
// buckets, preserving empty windows so callers see the full requested range.
// It is the core of Query.
func Downsample(points []types.Point, start, end, step int) []types.Bucket {
	rangeBuckets := bucketRange(start, end, step)
	sampled := sample(points, start, end, step)
	return fillSparse(rangeBuckets, sampled)
}

// bucketRange mirrors window.BucketsForRange to keep agg free of cross-package
// coupling in the hot path.
func bucketRange(start, end, step int) []types.Bucket {
	if step <= 0 {
		step = 60
	}
	if end <= start {
		return nil
	}
	first := floorWindow(int64(start), step)
	last := floorWindow(int64(end)-1, step)
	out := make([]types.Bucket, 0, (last-first)/int64(step)+1)
	for w := first; w <= last; w += int64(step) {
		out = append(out, types.Bucket{Start: w, End: w + int64(step)})
	}
	return out
}

// sample folds points into buckets without pre-allocating the range.
func sample(points []types.Point, start, end, step int) []types.Bucket {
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
		buckets[idx] = fold(buckets[idx], p)
	}
	return buckets
}

// fillSparse overlays sampled buckets over range buckets.
func fillSparse(rangeBuckets, sampled []types.Bucket) []types.Bucket {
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
