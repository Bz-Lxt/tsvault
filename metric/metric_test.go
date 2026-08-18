package metric

import "testing"

func TestCounters(t *testing.T) {
	c := New()
	c.Inc("a")
	c.Add("a", 2)
	c.Inc("b")
	if c.Get("a") != 3 || c.Get("b") != 1 {
		t.Fatalf("get: %d %d", c.Get("a"), c.Get("b"))
	}
	if len(c.Names()) != 2 {
		t.Fatal("names")
	}
	snap := c.Snapshot()
	if snap["a"] != 3 {
		t.Fatal("snapshot")
	}
	c.Reset()
	if c.Get("a") != 0 {
		t.Fatal("reset")
	}
}

func TestSnapshotOf(t *testing.T) {
	if SnapshotOf(nil) != nil {
		t.Fatal("nil snapshot")
	}
	c := New()
	c.Inc("x")
	if SnapshotOf(c)["x"] != 1 {
		t.Fatal("snapshot of")
	}
}

func TestRateRatio(t *testing.T) {
	if Ratio(1, 0) != 0 || Ratio(1, 4) != 0.25 {
		t.Fatal("ratio")
	}
	if Rate(60, 60) != 1 {
		t.Fatal("rate")
	}
	if Percent(1, 4) != 25 {
		t.Fatal("percent")
	}
	if Sum([]int64{1, 2, 3}) != 6 {
		t.Fatal("sum")
	}
	if Max([]int64{3, 1, 2}) != 3 {
		t.Fatal("max")
	}
}
