package idgen

import (
	"fmt"
	"sync/atomic"

	"github.com/Bz-Lxt/tsvault/clock"
	"github.com/Bz-Lxt/tsvault/digest"
)

var seq uint64

// Next returns a deterministic id for a point: the SHA-256 of the prefix, the
// formatted Beijing timestamp, and a process-global counter. The counter is
// the disambiguator so two points written in the same second never collide.
func Next(prefix string, clk clock.Clock) string {
	if clk == nil {
		clk = clock.Beijing{}
	}
	n := atomic.AddUint64(&seq, 1)
	c := digest.NewChain().
		AddString(prefix).
		AddString(clock.Format(clk.Now())).
		AddUint64(n)
	return c.Sum()
}

// ForPoint returns a content-addressed id for a single point so two equal
// writes collapse to the same id (and the store dedups via ON CONFLICT).
func ForPoint(series string, ts int64, value float64) string {
	c := digest.NewChain().
		AddString(series).
		AddUint64(uint64(ts)).
		AddString(fmt.Sprintf("%x", value))
	return c.Sum()
}

// ForSeries stamps a series with a creation id derived from name and time.
func ForSeries(name string, clk clock.Clock) string {
	if clk == nil {
		clk = clock.Beijing{}
	}
	return digest.Short(name+"|"+clock.Format(clk.Now()), 24)
}
