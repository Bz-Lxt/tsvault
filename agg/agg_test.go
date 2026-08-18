package agg

import (
	"math"
	"testing"

	"github.com/Bz-Lxt/tsvault/types"
)

func pts() []types.Point {
	return []types.Point{
		{Ts: 1, Value: 1}, {Ts: 2, Value: 2}, {Ts: 3, Value: 3},
		{Ts: 4, Value: 4}, {Ts: 5, Value: 5},
	}
}

func TestDownsampleBuckets(t *testing.T) {
	// step=2 over range (1,6) yields buckets [0,2),[2,4),[4,6).
	// Points 1->bucket0, 2,3->bucket1, 4,5->bucket2.
	buckets := Downsample(pts(), 1, 6, 2)
	if len(buckets) != 3 {
		t.Fatalf("buckets: %d", len(buckets))
	}
	if buckets[0].Count != 1 || buckets[0].Sum != 1 {
		t.Fatalf("bucket0: %+v", buckets[0])
	}
	if buckets[1].Count != 2 || buckets[1].Sum != 5 {
		t.Fatalf("bucket1: %+v", buckets[1])
	}
	if buckets[2].Count != 2 || buckets[2].Sum != 9 {
		t.Fatalf("bucket2: %+v", buckets[2])
	}
}

func TestReduceAndMerge(t *testing.T) {
	b := Reduce(pts())
	if b.Count != 5 || b.Sum != 15 || b.Min != 1 || b.Max != 5 || b.First != 1 || b.Last != 5 {
		t.Fatalf("reduce: %+v", b)
	}
	m := MergeBuckets(types.Bucket{Count: 2, Sum: 3, Min: 1, Max: 2, First: 1, Last: 2},
		types.Bucket{Count: 2, Sum: 7, Min: 3, Max: 4, First: 3, Last: 4})
	if m.Count != 4 || m.Sum != 10 || m.Min != 1 || m.Max != 4 || m.Last != 4 {
		t.Fatalf("merge: %+v", m)
	}
}

func TestPercentile(t *testing.T) {
	p := pts()
	if math.Abs(Percentile(p, 0)-1) > 1e-9 {
		t.Fatalf("p0: %v", Percentile(p, 0))
	}
	if math.Abs(Percentile(p, 100)-5) > 1e-9 {
		t.Fatalf("p100: %v", Percentile(p, 100))
	}
	if math.Abs(Median(p)-3) > 1e-9 {
		t.Fatalf("median: %v", Median(p))
	}
}

func TestStdDev(t *testing.T) {
	p := []types.Point{{Ts: 1, Value: 2}, {Ts: 2, Value: 4}, {Ts: 3, Value: 4}, {Ts: 4, Value: 4}, {Ts: 5, Value: 5}, {Ts: 6, Value: 5}, {Ts: 7, Value: 7}, {Ts: 8, Value: 9}}
	if math.Abs(StdDev(p)-2) > 1e-6 {
		t.Fatalf("stddev: %v", StdDev(p))
	}
}

func TestRateAndInterpolate(t *testing.T) {
	p := pts()
	if math.Abs(Rate(p)-1) > 1e-9 {
		t.Fatalf("rate: %v", Rate(p))
	}
	if math.Abs(LinearInterpolate(p, 2)-2) > 1e-9 {
		t.Fatalf("interp at 2: %v", LinearInterpolate(p, 2))
	}
	res := Resample(p, 1, 6, 1)
	if len(res) != 5 {
		t.Fatalf("resample: %d", len(res))
	}
}

func TestHistogram(t *testing.T) {
	h := Histogram(pts(), 1, 6, 5)
	if len(h) != 5 || h[0] != 1 || h[4] != 1 {
		t.Fatalf("histogram: %v", h)
	}
}

func TestAlignAndBound(t *testing.T) {
	s, e, step := Bound(63, 127, 10)
	if s != 60 || e != 130 || step != 10 {
		t.Fatalf("bound: %d %d %d", s, e, step)
	}
	if AlignFloor(63, 10) != 60 || AlignCeil(63, 10) != 70 {
		t.Fatal("align")
	}
}

func TestValuesAndCoalesce(t *testing.T) {
	buckets := Downsample(pts(), 1, 6, 1)
	vals := Values(buckets, types.ReducerLast)
	if len(vals) != 5 || vals[4] != 5 {
		t.Fatalf("values: %v", vals)
	}
	coalesced := Coalesce(buckets)
	if len(coalesced) != 1 {
		t.Fatalf("coalesce: %d", len(coalesced))
	}
	if coalesced[0].Count != 5 {
		t.Fatalf("coalesce count: %d", coalesced[0].Count)
	}
}
