package clock

import (
	"testing"
	"time"
)

func TestBeijingZone(t *testing.T) {
	now := Beijing{}.Now()
	if _, off := now.Zone(); off != 8*3600 {
		t.Fatalf("offset: %d", off)
	}
	if name := Name(); name != "Asia/Shanghai" {
		t.Fatalf("name: %s", name)
	}
}

func TestFormatParseRoundTrip(t *testing.T) {
	t0 := time.Unix(1700000000, 0).In(Zone())
	s := Format(t0)
	if s == "" {
		t.Fatal("format empty")
	}
	t1, err := Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	if !t1.Equal(t0) {
		t.Fatalf("round trip: %v != %v", t1, t0)
	}
	if Format(time.Time{}) != "" {
		t.Fatal("zero format")
	}
}

func TestFixedStepManual(t *testing.T) {
	f := Fixed{T: time.Unix(100, 0)}
	if f.Now().Unix() != 100 {
		t.Fatal("fixed")
	}
	s := NewStep(time.Unix(0, 0), time.Second)
	if s.Now().Unix() != 0 || s.Now().Unix() != 1 {
		t.Fatal("step")
	}
	m := NewManual(time.Unix(5, 0))
	m.Advance(time.Second)
	if m.Now().Unix() != 6 {
		t.Fatalf("manual: %d", m.Now().Unix())
	}
}

func TestAlign(t *testing.T) {
	t0 := time.Unix(63, 0).In(Zone())
	if AlignFloor(t0, 60).Unix() != 60 {
		t.Fatal("floor")
	}
	if AlignCeil(t0, 60).Unix() != 120 {
		t.Fatal("ceil")
	}
}

func TestSpan(t *testing.T) {
	s := NewSpan(10, 30)
	if s.Width() != 20 || !s.Contains(15) || s.Contains(30) {
		t.Fatalf("span: %+v", s)
	}
	parts := s.Split(2)
	if len(parts) != 2 {
		t.Fatalf("split: %d", len(parts))
	}
	m := s.Merge(NewSpan(25, 40))
	if m.End != 40 {
		t.Fatalf("merge: %+v", m)
	}
	if !s.Overlap(NewSpan(20, 25)) {
		t.Fatal("overlap")
	}
}
