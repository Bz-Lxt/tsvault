package types

import "testing"

func TestPointSortAndRange(t *testing.T) {
	ps := []Point{{Ts: 3}, {Ts: 1}, {Ts: 2}}
	SortPoints(ps)
	if ps[0].Ts != 1 || ps[2].Ts != 3 {
		t.Fatalf("sort: %+v", ps)
	}
	if !PointInRange(2, 1, 4) {
		t.Fatal("in range")
	}
	if PointInRange(4, 1, 4) {
		t.Fatal("end exclusive")
	}
}

func TestSeriesNormalization(t *testing.T) {
	s := NormalizeSeries(Series{Name: " CPU "})
	if s.Name != "CPU" || s.StepSec != 60 || s.Unit != "count" {
		t.Fatalf("norm: %+v", s)
	}
	if ValidSeriesName("bad/name") || ValidSeriesName("has space") || ValidSeriesName("") {
		t.Fatal("invalid accepted")
	}
	if !ValidSeriesName("cpu") {
		t.Fatal("valid rejected")
	}
}

func TestBucketReduce(t *testing.T) {
	b := Bucket{Count: 4, Sum: 10, Min: 1, Max: 4, First: 1, Last: 4}
	if b.Reduce(ReducerAvg) != 2.5 {
		t.Fatalf("avg: %v", b.Reduce(ReducerAvg))
	}
	if b.Reduce(ReducerSum) != 10 {
		t.Fatalf("sum: %v", b.Reduce(ReducerSum))
	}
	if b.Reduce(ReducerCount) != 4 {
		t.Fatalf("count: %v", b.Reduce(ReducerCount))
	}
	if b.Reduce("unknown") != 4 {
		t.Fatalf("default last: %v", b.Reduce("unknown"))
	}
}

func TestRollupBlockMerge(t *testing.T) {
	a := RollupBlock{Count: 2, Sum: 3, Min: 1, Max: 2, First: 1, Last: 2}
	b := RollupBlock{Count: 2, Sum: 5, Min: 2, Max: 3, First: 2, Last: 3}
	a.MergeBlock(b)
	if a.Count != 4 || a.Sum != 8 || a.Min != 1 || a.Max != 3 || a.Last != 3 {
		t.Fatalf("merge: %+v", a)
	}
}

func TestSentinelAndKnown(t *testing.T) {
	if Sentinel(StatusNotFound) != ErrNotFound {
		t.Fatal("sentinel")
	}
	if Sentinel("") != nil {
		t.Fatal("empty sentinel")
	}
	if !KnownReducer(ReducerAvg) || KnownReducer("nope") {
		t.Fatal("known reducer")
	}
	if !KnownStatus(StatusWritten) || KnownStatus("nope") {
		t.Fatal("known status")
	}
	if !IsCancel(ErrCanceled) {
		t.Fatal("is cancel")
	}
}

func TestRequestValidate(t *testing.T) {
	q := RangeQuery{Series: "cpu", Start: 1, End: 10, Step: 2, Reducer: ReducerLast}
	if err := q.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if q.BucketCount() != 4 {
		t.Fatalf("buckets: %d", q.BucketCount())
	}
	w := WriteRequest{Series: "cpu", Points: []Point{{Ts: 1}}}
	if err := w.Validate(); err != nil {
		t.Fatalf("write validate: %v", err)
	}
}

func TestPointHelpers(t *testing.T) {
	ps := []Point{{Ts: 1, Value: 3}, {Ts: 2, Value: 1}, {Ts: 3, Value: 2}}
	SortByValue(ps)
	if ps[0].Value != 1 {
		t.Fatal("sort by value")
	}
	if MinValue(ps) != 1 || MaxValue(ps) != 3 || SumValue(ps) != 6 {
		t.Fatal("min/max/sum")
	}
	dup := DedupByTs([]Point{{Ts: 1}, {Ts: 1}, {Ts: 2}})
	if len(dup) != 2 {
		t.Fatalf("dedup: %d", len(dup))
	}
}
