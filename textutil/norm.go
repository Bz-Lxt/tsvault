package textutil

import "strings"

// Clip trims surrounding whitespace and caps length at n. n <= 0 disables the cap.
func Clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n]
}

// NonEmpty reports whether s has at least one non-whitespace character.
func NonEmpty(s string) bool { return strings.TrimSpace(s) != "" }

// SplitCSV splits a comma list and trims each element, dropping empties.
func SplitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// JoinCSV trims and joins items, dropping empties.
func JoinCSV(items []string) string {
	clean := make([]string, 0, len(items))
	for _, it := range items {
		it = strings.TrimSpace(it)
		if it != "" {
			clean = append(clean, it)
		}
	}
	return strings.Join(clean, ",")
}

// Lower trims and lowercases s.
func Lower(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// Snake converts a space- or camel input into snake_case for stable storage keys.
func Snake(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return s
	}
	out := make([]byte, 0, len(s)+4)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == ' ' || c == '-' || c == '\t':
			out = append(out, '_')
		case c == '_' || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9'):
			out = append(out, c)
		default:
			out = append(out, '_')
		}
	}
	return string(out)
}
