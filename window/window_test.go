package window

import (
	"testing"

	"github.com/Bz-Lxt/tsvault/types"
)

func TestTumblingBuckets(t *testing.T) {
	pts := []types.Point{{Ts: 1, Value: 1}, {Ts: 2, Value: 2}, {Ts: 5, Value: 5}}
	buckets := Tumbling(pts, 0, 10, 2)
	// floor(1/2)=0, floor(2/2)=2, floor(5/2)=4 -> 3 distinct windows.
	if len(buckets) != 3 {
		t.Fatalf("buckets: %d", len(buckets))
	}
	var total int
	for _, b := range buckets {
		total += b.Count
	}
	if total != 3 {
		t.Fatalf("total: %d", total)
	}
}

func TestSliding(t *testing.T) {
	pts := []types.Point{{Ts: 1, Value: 1}, {Ts: 2, Value: 2}, {Ts: 5, Value: 5}}
	buckets := Sliding(pts, 0, 2, 1)
	if len(buckets) == 0 {
		t.Fatal("sliding empty")
	}
}

func TestCover(t *testing.T) {
	buckets := []types.Bucket{{Start: 0, End: 2}, {Start: 2, End: 4}, {Start: 4, End: 6}}
	if !Cover(buckets, 0, 6) {
		t.Fatal("cover")
	}
	if Cover(buckets, 0, 7) {
		t.Fatal("no cover 7")
	}
	gaps := []types.Bucket{{Start: 0, End: 2}, {Start: 3, End: 5}}
	if Cover(gaps, 0, 5) {
		t.Fatal("gap covered")
	}
}

func TestQuantizeAndSuggest(t *testing.T) {
	pts := []types.Point{{Ts: 1, Value: 1}, {Ts: 2, Value: 2}, {Ts: 61, Value: 3}}
	q := Quantize(pts, 60)
	// floor(1/60)=0, floor(2/60)=0, floor(61/60)=60.
	if q[0] != 2 || q[60] != 1 {
		t.Fatalf("quantize: %v", q)
	}
	w := SuggestWindow(pts, 2)
	if w <= 0 {
		t.Fatalf("suggest: %d", w)
	}
}

func TestGapSeriesAndDensity(t *testing.T) {
	buckets := []types.Bucket{
		{Start: 0, End: 1, Count: 1},
		{Start: 1, End: 2, Count: 0},
		{Start: 2, End: 3, Count: 0},
		{Start: 3, End: 4, Count: 1},
	}
	gs, ge := GapSeries(buckets)
	if gs != 1 || ge != 3 {
		t.Fatalf("gap: %d-%d", gs, ge)
	}
	if Density(buckets) <= 0 || Density(buckets) >= 1 {
		t.Fatalf("density: %v", Density(buckets))
	}
}

func TestBucketize(t *testing.T) {
	buckets := []types.Bucket{
		{Start: 0, End: 1, Count: 1, Sum: 1, Min: 1, Max: 1, First: 1, Last: 1},
		{Start: 1, End: 2, Count: 1, Sum: 2, Min: 2, Max: 2, First: 2, Last: 2},
	}
	out := Bucketize(buckets, 2)
	if len(out) != 1 || out[0].Count != 2 {
		t.Fatalf("bucketize: %+v", out)
	}
}
