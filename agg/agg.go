package agg

import "github.com/Bz-Lxt/tsvault/types"

// Reduce points into a single Bucket aggregate. Points are assumed already in
// the window; this only folds values.
func Reduce(points []types.Point) types.Bucket {
	var b types.Bucket
	for _, p := range points {
		b = fold(b, p)
	}
	return b
}

// ReduceNamed applies the named reducer to a bucket and returns the scalar.
func ReduceNamed(b types.Bucket, reducer string) float64 { return b.Reduce(reducer) }

// Fold folds one point into an accumulator bucket.
func Fold(b types.Bucket, p types.Point) types.Bucket { return fold(b, p) }

func fold(b types.Bucket, p types.Point) types.Bucket {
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

// MergeBuckets combines two buckets covering adjacent windows into one. The
// caller is responsible for keeping window boundaries aligned (a.End == b.Start).
func MergeBuckets(a, b types.Bucket) types.Bucket {
	if a.Count == 0 {
		return b
	}
	if b.Count == 0 {
		return a
	}
	out := types.Bucket{
		Start: a.Start, End: b.End,
		Count: a.Count + b.Count,
		Sum:   a.Sum + b.Sum,
		First: a.First,
		Last:  b.Last,
	}
	if b.Min < a.Min {
		out.Min = b.Min
	} else {
		out.Min = a.Min
	}
	if b.Max > a.Max {
		out.Max = b.Max
	} else {
		out.Max = a.Max
	}
	return out
}

// Coalesce merges adjacent buckets (same End == next Start) into wider ones.
// It is the in-memory half of Rollup: when the caller passes buckets that tile
// a window, Coalesce turns them into a single block.
func Coalesce(buckets []types.Bucket) []types.Bucket {
	if len(buckets) == 0 {
		return nil
	}
	out := make([]types.Bucket, 0, len(buckets))
	cur := buckets[0]
	for i := 1; i < len(buckets); i++ {
		b := buckets[i]
		if b.Start == cur.End {
			cur = MergeBuckets(cur, b)
			continue
		}
		out = append(out, cur)
		cur = b
	}
	out = append(out, cur)
	return out
}
