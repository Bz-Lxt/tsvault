package idgen

import (
	"fmt"
	"strings"

	"github.com/Bz-Lxt/tsvault/clock"
	"github.com/Bz-Lxt/tsvault/digest"
)

// ShortID returns a short, non-unique but collision-resistant token suitable
// for display labels. It is NOT a primary key.
func ShortID(prefix string, clk clock.Clock) string {
	if clk == nil {
		clk = clock.Beijing{}
	}
	c := digest.NewChain().
		AddString(prefix).
		AddString(clock.Format(clk.Now())).
		AddString(fmt.Sprintf("%d", clk.Now().UnixNano()))
	return c.Sum()[:12]
}

// JoinID composes a human-readable compound key "series#point".
func JoinID(series, point string) string {
	return fmt.Sprintf("%s#%s", series, point)
}

// SplitID is the inverse of JoinID.
func SplitID(s string) (series, point string) {
	idx := strings.Index(s, "#")
	if idx < 0 {
		return s, ""
	}
	return s[:idx], s[idx+1:]
}
