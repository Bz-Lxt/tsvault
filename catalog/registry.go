// Package catalog owns the in-memory registry of series and their retention
// policies. It is the source of truth the engine consults before a Write to
// decide whether a series exists and what its default step and retention are,
// and the structure the ops page renders as the series list.
package catalog

import (
	"sort"
	"sync"

	"github.com/Bz-Lxt/tsvault/textutil"
	"github.com/Bz-Lxt/tsvault/types"
)

// Catalog is a thread-safe registry keyed by normalized series name.
type Catalog struct {
	mu     sync.RWMutex
	series map[string]types.Series
}

// New returns an empty catalog.
func New() *Catalog { return &Catalog{series: map[string]types.Series{}} }

// Register inserts or updates a series. The name is normalized to lowercase
// and trimmed; an invalid name is rejected.
func (c *Catalog) Register(s types.Series) (types.Series, error) {
	s = types.NormalizeSeries(s)
	if !types.ValidSeriesName(s.Name) {
		return s, types.ErrInvalid
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if old, ok := c.series[s.Name]; ok {
		// Preserve the creation stamp of the first registration.
		s.Created = old.Created
	}
	c.series[s.Name] = s
	return s, nil
}

// Get returns a series by name, or types.ErrNotFound.
func (c *Catalog) Get(name string) (types.Series, error) {
	name = textutil.Lower(name)
	c.mu.RLock()
	defer c.mu.RUnlock()
	s, ok := c.series[name]
	if !ok {
		return s, types.ErrNotFound
	}
	return s, nil
}

// Has reports whether a series is registered.
func (c *Catalog) Has(name string) bool {
	name = textutil.Lower(name)
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, ok := c.series[name]
	return ok
}

// Remove drops a series from the registry.
func (c *Catalog) Remove(name string) {
	name = textutil.Lower(name)
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.series, name)
}

// All returns every registered series, sorted by name.
func (c *Catalog) All() []types.Series {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]types.Series, 0, len(c.series))
	for _, s := range c.series {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Count returns the number of registered series.
func (c *Catalog) Count() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.series)
}

// Names returns the sorted series names.
func (c *Catalog) Names() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]string, 0, len(c.series))
	for name := range c.series {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// Match returns the series whose names satisfy a glob pattern.
func (c *Catalog) Match(pattern string) []types.Series {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]types.Series, 0)
	for name, s := range c.series {
		if types.SeriesMatch(name, pattern) {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// StepOf returns the configured step for a series, defaulting to 60.
func (c *Catalog) StepOf(name string) int {
	s, err := c.Get(name)
	if err != nil || s.StepSec <= 0 {
		return 60
	}
	return s.StepSec
}

// RetentionOf returns the configured retention seconds for a series.
func (c *Catalog) RetentionOf(name string) int64 {
	s, err := c.Get(name)
	if err != nil {
		return 0
	}
	return s.RetentionSec
}

// Touch updates the series' Updated field to stamp.
func (c *Catalog) Touch(name, stamp string) {
	name = textutil.Lower(name)
	c.mu.Lock()
	defer c.mu.Unlock()
	if s, ok := c.series[name]; ok {
		s.Updated = stamp
		c.series[name] = s
	}
}
