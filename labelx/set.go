package labelx

import (
	"sort"
	"strings"
)

// Label is a single tag on a point, normalized to a string pair.
type Label struct {
	Name  string
	Value string
}

// Normalize trims spaces and lowercases a label name/value pair.
func (l Label) Normalize() Label {
	return Label{Name: strings.ToLower(strings.TrimSpace(l.Name)), Value: strings.TrimSpace(l.Value)}
}

// Set is an immutable, canonical label set. The key form is "name=value"
// pairs joined by "," in sorted order so two sets with the same labels have
// the same Key regardless of input order.
type Set struct {
	pairs []Label
	key    string
}

// NewSet builds a canonical set from raw labels, dropping empties.
func NewSet(labels []Label) Set {
	seen := map[string]bool{}
	pairs := make([]Label, 0, len(labels))
	for _, l := range labels {
		l = l.Normalize()
		if l.Name == "" {
			continue
		}
		if seen[l.Name] {
			continue
		}
		seen[l.Name] = true
		pairs = append(pairs, l)
	}
	sort.Slice(pairs, func(i, j int) bool { return pairs[i].Name < pairs[j].Name })
	return Set{pairs: pairs, key: buildKey(pairs)}
}

func buildKey(pairs []Label) string {
	if len(pairs) == 0 {
		return ""
	}
	var b strings.Builder
	for i, p := range pairs {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(p.Name)
		b.WriteByte('=')
		b.WriteString(p.Value)
	}
	return b.String()
}

// Key returns the canonical string form.
func (s Set) Key() string { return s.key }

// Pairs returns a value copy of the labels.
func (s Set) Pairs() []Label {
	if len(s.pairs) == 0 {
		return nil
	}
	out := make([]Label, len(s.pairs))
	copy(out, s.pairs)
	return out
}

// Empty reports whether the set has no labels.
func (s Set) Empty() bool { return len(s.pairs) == 0 }

// Get returns the value of a named label, or "".
func (s Set) Get(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	for _, p := range s.pairs {
		if p.Name == name {
			return p.Value
		}
	}
	return ""
}

// Match reports whether the set carries a (name,value) pair.
func (s Set) Match(name, value string) bool {
	return s.Get(name) == value
}
