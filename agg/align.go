package agg

import "github.com/Bz-Lxt/tsvault/types"

// AlignFloor truncates ts down to a multiple of step.
func AlignFloor(ts int64, step int) int64 {
	if step <= 0 {
		return ts
	}
	w := ts / int64(step) * int64(step)
	if ts < 0 && ts%int64(step) != 0 {
		w -= int64(step)
	}
	return w
}

// AlignCeil rounds ts up to the next multiple of step.
func AlignCeil(ts int64, step int) int64 {
	if step <= 0 {
		return ts
	}
	if r := ts % int64(step); r != 0 {
		ts += int64(step) - r
	}
	return ts
}

// Bound snaps (start,end) to step boundaries and clamps end>start. The returned
// step is at least 1 so downstream loops terminate.
func Bound(start, end, step int) (int64, int64, int) {
	if step <= 0 {
		step = 60
	}
	s := AlignFloor(int64(start), step)
	e := AlignCeil(int64(end), step)
	if e <= s {
		e = s + int64(step)
	}
	return s, e, step
}

// ToBlock converts a bucket and series metadata into a durable RollupBlock.
func ToBlock(series string, b types.Bucket, window int, stamp string) types.RollupBlock {
	return types.RollupBlock{
		Series: series, Start: b.Start, End: b.End,
		Count: b.Count, Sum: b.Sum, Min: b.Min, Max: b.Max,
		First: b.First, Last: b.Last, Window: window, Stamp: stamp,
	}
}

// PickReducer resolves the reducer string, defaulting to "last".
func PickReducer(r string) string {
	if !types.KnownReducer(r) {
		return types.ReducerLast
	}
	return r
}

// Values projects buckets through a reducer into a flat float series.
func Values(buckets []types.Bucket, reducer string) []float64 {
	out := make([]float64, 0, len(buckets))
	r := PickReducer(reducer)
	for _, b := range buckets {
		out = append(out, b.Reduce(r))
	}
	return out
}
