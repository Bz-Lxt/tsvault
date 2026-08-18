package catalog

import (
	"testing"

	"github.com/Bz-Lxt/tsvault/types"
)

func TestRegisterGetRemove(t *testing.T) {
	c := New()
	if _, err := c.Get("missing"); err == nil {
		t.Fatal("expected not found")
	}
	s, err := c.Register(types.Series{Name: "cpu", StepSec: 15})
	if err != nil {
		t.Fatal(err)
	}
	if s.Name != "cpu" || s.StepSec != 15 {
		t.Fatalf("register: %+v", s)
	}
	if !c.Has("cpu") {
		t.Fatal("has")
	}
	if c.StepOf("cpu") != 15 {
		t.Fatalf("step: %d", c.StepOf("cpu"))
	}
	c.Remove("cpu")
	if c.Has("cpu") {
		t.Fatal("not removed")
	}
}

func TestAllAndMatch(t *testing.T) {
	c := New()
	_, _ = c.Register(types.Series{Name: "cpu"})
	_, _ = c.Register(types.Series{Name: "mem"})
	_, _ = c.Register(types.Series{Name: "disk"})
	all := c.All()
	if len(all) != 3 {
		t.Fatalf("all: %d", len(all))
	}
	matched := c.Match("c*")
	if len(matched) != 1 || matched[0].Name != "cpu" {
		t.Fatalf("match: %+v", matched)
	}
}

func TestRetentionScan(t *testing.T) {
	c := New()
	_, _ = c.Register(types.Series{Name: "a", RetentionSec: 3600})
	_, _ = c.Register(types.Series{Name: "b", RetentionSec: 0})
	rows := c.RetentionScan(7200)
	if len(rows) != 1 || rows[0].Name != "a" || rows[0].Before != 3600 {
		t.Fatalf("retention: %+v", rows)
	}
}

func TestUnitsAndFilter(t *testing.T) {
	c := New()
	_, _ = c.Register(types.Series{Name: "a", Unit: "pct"})
	_, _ = c.Register(types.Series{Name: "b", Unit: "pct"})
	_, _ = c.Register(types.Series{Name: "c", Unit: "kbps"})
	units := c.Units()
	if len(units) != 2 {
		t.Fatalf("units: %v", units)
	}
	names := c.FilterUnit("pct")
	if len(names) != 2 {
		t.Fatalf("filter: %v", names)
	}
}

func TestCloneAndMerge(t *testing.T) {
	c := New()
	_, _ = c.Register(types.Series{Name: "a"})
	cp := c.Clone()
	if cp.Count() != 1 {
		t.Fatal("clone")
	}
	other := New()
	_, _ = other.Register(types.Series{Name: "b"})
	c.Merge(other)
	if c.Count() != 2 {
		t.Fatalf("merge: %d", c.Count())
	}
}

func TestSummarize(t *testing.T) {
	c := New()
	_, _ = c.Register(types.Series{Name: "a", StepSec: 30, Unit: "pct"})
	stats := map[string][2]int{"a": {5, 2}}
	rows := Summarize(c, stats)
	if len(rows) != 1 || rows[0].Points != 5 || rows[0].Blocks != 2 {
		t.Fatalf("summarize: %+v", rows)
	}
}
