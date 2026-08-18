package engine

import (
	"context"
	"strconv"

	"github.com/Bz-Lxt/tsvault/metric"
	"github.com/Bz-Lxt/tsvault/store"
	"github.com/Bz-Lxt/tsvault/types"
)

// RecentPoints returns the last limit raw points for the ops "recent" view.
func (v *Vault) RecentPoints(ctx context.Context, limit int) ([]store.RecentRow, error) {
	if limit <= 0 {
		limit = 20
	}
	return v.db.RecentPoints(ctx, limit)
}

// RecentErrors returns the last limit non-written points for the ops error view.
func (v *Vault) RecentErrors(ctx context.Context, limit int) ([]store.RecentRow, error) {
	if limit <= 0 {
		limit = 20
	}
	return v.db.RecentErrors(ctx, limit)
}

// Readiness reports whether the engine has an open store and journal, used by
// /health to signal readiness beyond "process alive".
func (v *Vault) Readiness() bool {
	return v != nil && v.db != nil && v.wal != nil
}

// RetentionAdvice returns the suggested expire cutoff (now - retention) for a
// series, or zero if the series has no retention policy.
func (v *Vault) RetentionAdvice(ctx context.Context, name string) (int64, error) {
	s, err := v.db.GetSeries(ctx, normalizeName(name))
	if err != nil {
		return 0, err
	}
	if s.RetentionSec <= 0 {
		return 0, nil
	}
	return v.clock.Now().Unix() - s.RetentionSec, nil
}

// HealthSummary aggregates a snapshot for the ops dashboard.
type HealthSummary struct {
	Status   string           `json:"status"`
	Counters map[string]int64 `json:"counters"`
	Events   int              `json:"events"`
}

// Health returns the summary the /health endpoint renders.
func (v *Vault) Health() HealthSummary {
	return HealthSummary{
		Status:   "ok",
		Counters: metric.SnapshotOf(v.metric),
		Events:   v.events.Len(),
	}
}

// ListSeriesPublic is the exported wrapper ListSeries uses so HTTP handlers
// can share the engine's normalized view.
func (v *Vault) ListSeriesPublic(ctx context.Context) ([]types.Series, error) {
	return v.ListSeries(ctx)
}

// EnsureSeries exported wrapper around the internal auto-registration path.
func (v *Vault) EnsureSeries(ctx context.Context, name string) error {
	return v.ensureSeries(ctx, normalizeName(name))
}

// SnapshotStats returns (series count, recent event count) for the ops page.
func (v *Vault) SnapshotStats(ctx context.Context) (int, int, error) {
	series, err := v.db.CountSeries(ctx)
	if err != nil {
		return 0, 0, err
	}
	return series, v.events.Len(), nil
}

// RenderCounters returns the counters as a stable, renderable name=value list
// for the fallback HTML page.
func (v *Vault) RenderCounters() string {
	snap := v.metric.Snapshot()
	out := ""
	for k, val := range snap {
		if out != "" {
			out += " "
		}
		out += k + "=" + strconv.FormatInt(val, 10)
	}
	return out
}
