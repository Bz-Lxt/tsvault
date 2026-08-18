package labelx

import "testing"

func TestNewSetCanonical(t *testing.T) {
	s1 := NewSet([]Label{{Name: "zone", Value: "a"}, {Name: "host", Value: "h1"}})
	s2 := NewSet([]Label{{Name: "host", Value: "h1"}, {Name: "zone", Value: "a"}})
	if s1.Key() != s2.Key() {
		t.Fatalf("not canonical: %q %q", s1.Key(), s2.Key())
	}
	if s1.Get("zone") != "a" || s1.Get("missing") != "" {
		t.Fatal("get")
	}
}

func TestParse(t *testing.T) {
	s := Parse("zone=a,host=h1")
	if s.Get("zone") != "a" || s.Get("host") != "h1" {
		t.Fatalf("parse: %q", s.Key())
	}
}

func TestMergeWithout(t *testing.T) {
	a := NewSet([]Label{{Name: "a", Value: "1"}})
	b := NewSet([]Label{{Name: "b", Value: "2"}})
	m := Merge(a, b)
	if m.Get("a") != "1" || m.Get("b") != "2" {
		t.Fatal("merge")
	}
	w := Without(m, "a")
	if w.Get("a") != "" || w.Get("b") != "2" {
		t.Fatalf("without: %q", w.Key())
	}
}

func TestMatcher(t *testing.T) {
	m := NewMatcher("zone=a,host=h1*")
	s := NewSet([]Label{{Name: "zone", Value: "a"}, {Name: "host", Value: "h123"}})
	if !m.Match(s) {
		t.Fatal("match")
	}
	s2 := NewSet([]Label{{Name: "zone", Value: "b"}, {Name: "host", Value: "h1"}})
	if m.Match(s2) {
		t.Fatal("should not match")
	}
}

func TestFilterSelect(t *testing.T) {
	m := NewMatcher("zone=a")
	sets := []Set{
		NewSet([]Label{{Name: "zone", Value: "a"}}),
		NewSet([]Label{{Name: "zone", Value: "b"}}),
	}
	if len(m.Filter(sets)) != 1 {
		t.Fatal("filter")
	}
	if len(m.SelectNames(sets)) != 1 {
		t.Fatal("select names")
	}
}
