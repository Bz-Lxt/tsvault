package idgen

import "github.com/Bz-Lxt/tsvault/digest"

// Many generates n fresh ids under prefix. n <= 0 yields nil.
func Many(prefix string, n int) []string {
	if n <= 0 {
		return nil
	}
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, Next(prefix, nil))
	}
	return out
}

// Short is a convenience wrapper around digest.Short for callers that already
// hold a full id.
func Short(id string, n int) string { return digest.Short(id, n) }

// Tag stamps a short prefix tag used by the ops page to render ids compactly.
func Tag(prefix string) string { return prefix + "-" + digest.Short(Next(prefix, nil), 8) }
