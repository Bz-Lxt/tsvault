package idgen

import (
	"testing"

	"github.com/Bz-Lxt/tsvault/clock"
)

func TestNextUnique(t *testing.T) {
	clk := clock.Fixed{}
	a := Next("cpu", clk)
	b := Next("cpu", clk)
	if a == b {
		t.Fatal("not unique")
	}
}

func TestForPointDeterministic(t *testing.T) {
	if ForPoint("cpu", 1, 2.5) != ForPoint("cpu", 1, 2.5) {
		t.Fatal("forpoint not deterministic")
	}
	if ForPoint("cpu", 1, 2.5) == ForPoint("cpu", 2, 2.5) {
		t.Fatal("forpoint collision")
	}
}

func TestManyAndShort(t *testing.T) {
	ids := Many("x", 5)
	if len(ids) != 5 {
		t.Fatalf("many: %d", len(ids))
	}
	if Many("x", 0) != nil {
		t.Fatal("many 0")
	}
	if len(Short("abcabcabcabcabcabcabc", 6)) != 6 {
		t.Fatal("short")
	}
}

func TestTagAndShortID(t *testing.T) {
	if Tag("cpu") == "" {
		t.Fatal("tag")
	}
	if len(ShortID("x", clock.Fixed{})) != 12 {
		t.Fatal("shortid")
	}
	if s, p := SplitID(JoinID("cpu", "p1")); s != "cpu" || p != "p1" {
		t.Fatalf("join/split: %q %q", s, p)
	}
}
