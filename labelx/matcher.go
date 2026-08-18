package labelx

import "strings"

// Matcher evaluates a label selector against a Set. A matcher is a list of
// (name, value, op) terms ANDed together; an empty list matches everything.
type Matcher struct {
	Terms []Term
}

// Term is one equality or prefix check.
type Term struct {
	Name  string
	Value string
	Prefix bool
}

// NewMatcher parses "name=value,name=value*" selectors into a matcher.
func NewMatcher(expr string) Matcher {
	if strings.TrimSpace(expr) == "" {
		return Matcher{}
	}
	parts := strings.Split(expr, ",")
	terms := make([]Term, 0, len(parts))
	for _, p := range parts {
		eq := strings.IndexByte(p, '=')
		if eq < 0 {
			continue
		}
		name := strings.TrimSpace(p[:eq])
		value := strings.TrimSpace(p[eq+1:])
		prefix := strings.HasSuffix(value, "*")
		if prefix {
			value = strings.TrimSuffix(value, "*")
		}
		terms = append(terms, Term{Name: name, Value: value, Prefix: prefix})
	}
	return Matcher{Terms: terms}
}

// Match reports whether the set satisfies every term.
func (m Matcher) Match(s Set) bool {
	for _, t := range m.Terms {
		v := s.Get(t.Name)
		if t.Prefix {
			if !strings.HasPrefix(v, t.Value) {
				return false
			}
		} else if v != t.Value {
			return false
		}
	}
	return true
}

// Empty reports whether the matcher has no terms.
func (m Matcher) Empty() bool { return len(m.Terms) == 0 }

// String renders the matcher back to selector form.
func (m Matcher) String() string {
	out := strings.Builder{}
	for i, t := range m.Terms {
		if i > 0 {
			out.WriteByte(',')
		}
		out.WriteString(t.Name)
		out.WriteByte('=')
		out.WriteString(t.Value)
		if t.Prefix {
			out.WriteByte('*')
		}
	}
	return out.String()
}

// Filter applies the matcher to a slice of sets, returning the matching subset.
func (m Matcher) Filter(sets []Set) []Set {
	if m.Empty() {
		return sets
	}
	out := make([]Set, 0, len(sets))
	for _, s := range sets {
		if m.Match(s) {
			out = append(out, s)
		}
	}
	return out
}

// SelectNames returns the label-set strings that satisfy the matcher.
func (m Matcher) SelectNames(sets []Set) []string {
	out := make([]string, 0, len(sets))
	for _, s := range sets {
		if m.Match(s) {
			out = append(out, s.Key())
		}
	}
	return out
}

// Names returns the distinct label names referenced by the matcher.
func (m Matcher) Names() []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(m.Terms))
	for _, t := range m.Terms {
		if !seen[t.Name] {
			seen[t.Name] = true
			out = append(out, t.Name)
		}
	}
	return out
}

// Equal compares two matchers by their string form.
func (m Matcher) Equal(o Matcher) bool { return m.String() == o.String() }
