package labelx

import (
	"sort"
	"strings"
)

// Parse takes "k1=v1,k2=v2" and returns a canonical Set.
func Parse(s string) Set {
	if strings.TrimSpace(s) == "" {
		return NewSet(nil)
	}
	parts := strings.Split(s, ",")
	labels := make([]Label, 0, len(parts))
	for _, p := range parts {
		eq := strings.IndexByte(p, '=')
		if eq < 0 {
			continue
		}
		labels = append(labels, Label{Name: p[:eq], Value: p[eq+1:]})
	}
	return NewSet(labels)
}

// Merge combines two sets; later labels with the same name win.
func Merge(a, b Set) Set {
	merged := make([]Label, 0, len(a.pairs)+len(b.pairs))
	merged = append(merged, a.pairs...)
	merged = append(merged, b.pairs...)
	return NewSet(merged)
}

// Without returns a set with name removed.
func Without(s Set, name string) Set {
	name = strings.ToLower(strings.TrimSpace(name))
	out := make([]Label, 0, len(s.pairs))
	for _, p := range s.pairs {
		if p.Name != name {
			out = append(out, p)
		}
	}
	return NewSet(out)
}

// Keys returns the sorted label names.
func Keys(s Set) []string {
	out := make([]string, 0, len(s.pairs))
	for _, p := range s.pairs {
		out = append(out, p.Name)
	}
	sort.Strings(out)
	return out
}

// Count returns the number of labels.
func Count(s Set) int { return len(s.pairs) }
