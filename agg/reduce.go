package agg

import "github.com/Bz-Lxt/tsvault/types"

// ReduceStream applies the named reducer across a streaming list of buckets,
// returning the scalar summary value. It is the public projection Query and
// the ops page use to render "latest"/"avg" tiles.
func ReduceStream(buckets []types.Bucket, reducer string) float64 {
	var acc types.Bucket
	for _, b := range buckets {
		acc = MergeBuckets(acc, b)
	}
	return acc.Reduce(PickReducer(reducer))
}

// CountSum returns (count, sum) over buckets without allocating a map.
func CountSum(buckets []types.Bucket) (int, float64) {
	var count int
	var sum float64
	for _, b := range buckets {
		count += b.Count
		sum += b.Sum
	}
	return count, sum
}

// Extent returns the (min, max) timestamp seen across buckets.
func Extent(buckets []types.Bucket) (int64, int64) {
	if len(buckets) == 0 {
		return 0, 0
	}
	lo, hi := buckets[0].Start, buckets[0].End
	for _, b := range buckets[1:] {
		if b.Start < lo {
			lo = b.Start
		}
		if b.End > hi {
			hi = b.End
		}
	}
	return lo, hi
}

// NonEmpty filters out zero-count buckets.
func NonEmpty(buckets []types.Bucket) []types.Bucket {
	out := make([]types.Bucket, 0, len(buckets))
	for _, b := range buckets {
		if !b.Empty() {
			out = append(out, b)
		}
	}
	return out
}

// Latest returns the Last value of the final non-empty bucket, or 0.
func Latest(buckets []types.Bucket) float64 {
	for i := len(buckets) - 1; i >= 0; i-- {
		if !buckets[i].Empty() {
			return buckets[i].Last
		}
	}
	return 0
}
