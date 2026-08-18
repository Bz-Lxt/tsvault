package catalog

import (
	"sort"

	"github.com/Bz-Lxt/tsvault/types"
)

// RetentionRow pairs a series with the unix-second cutoff beyond which its
// raw points and rollup blocks should be expired.
type RetentionRow struct {
	Name   string
	Before int64
}

// RetentionScan returns the series that have a retention policy, alongside the
// cutoff timestamp computed from now. A series with retention_sec <= 0 is
// skipped (never-expire).
func (c *Catalog) RetentionScan(nowUnix int64) []RetentionRow {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]RetentionRow, 0, len(c.series))
	for _, s := range c.series {
		if s.RetentionSec <= 0 {
			continue
		}
		out = append(out, RetentionRow{Name: s.Name, Before: nowUnix - s.RetentionSec})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// SummaryStat is the per-series summary the ops list view renders.
type SummaryStat struct {
	Name   string
	Step   int
	Unit   string
	Points int
	Blocks int
}

// Summarize merges catalog entries with point/block counts.
func Summarize(c *Catalog, stats map[string][2]int) []SummaryStat {
	all := c.All()
	out := make([]SummaryStat, 0, len(all))
	for _, s := range all {
		counts := stats[s.Name]
		out = append(out, SummaryStat{
			Name: s.Name, Step: s.StepSec, Unit: s.Unit,
			Points: counts[0], Blocks: counts[1],
		})
	}
	return out
}

// FilterUnit returns the series names sharing a unit.
func (c *Catalog) FilterUnit(unit string) []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]string, 0)
	for _, s := range c.series {
		if s.Unit == unit {
			out = append(out, s.Name)
		}
	}
	sort.Strings(out)
	return out
}

// Units returns the distinct units in use, sorted.
func (c *Catalog) Units() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	seen := map[string]bool{}
	out := make([]string, 0)
	for _, s := range c.series {
		if !seen[s.Unit] {
			seen[s.Unit] = true
			out = append(out, s.Unit)
		}
	}
	sort.Strings(out)
	return out
}

// Clone returns a snapshot copy of the catalog suitable for read-only access
// without contending on the lock.
func (c *Catalog) Clone() *Catalog {
	c.mu.RLock()
	defer c.mu.RUnlock()
	cp := &Catalog{series: make(map[string]types.Series, len(c.series))}
	for k, v := range c.series {
		cp.series[k] = v
	}
	return cp
}

// Merge folds another catalog's series into c, with incoming values winning on
// name collision.
func (c *Catalog) Merge(other *Catalog) {
	if other == nil {
		return
	}
	for _, s := range other.All() {
		_, _ = c.Register(s)
	}
}

// Reset empties the catalog.
func (c *Catalog) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.series = map[string]types.Series{}
}
