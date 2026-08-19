package engine

import (
	"context"
	"sort"

	"github.com/Bz-Lxt/tsvault/agg"
	"github.com/Bz-Lxt/tsvault/event"
	"github.com/Bz-Lxt/tsvault/store"
	"github.com/Bz-Lxt/tsvault/types"
)

// Query downsamples the raw points of a series over [start,end) into
// step-sized buckets. When rollup blocks cover part of the range they are
// preferred over re-scanning raw points, which keeps coarse queries cheap.
func (v *Vault) Query(ctx context.Context, series string, start, end, step int, reducer string) (types.Summary, error) {
	series = normalizeName(series)
	summary := types.Summary{Series: series, Start: int64(start), End: int64(end), Step: step, Reducer: agg.PickReducer(reducer)}
	if err := ctx.Err(); err != nil {
		return summary, types.ErrCanceled
	}
	if !types.ValidSeriesName(series) {
		return summary, types.ErrInvalid
	}
	if step <= 0 {
		step = 60
	}
	summary.Step = step

	// Prefer durable rollup blocks when they cover the requested step.
	blocks, err := v.db.BlocksInRange(ctx, series, int64(start), int64(end))
	if err != nil {
		return summary, err
	}
	var points []types.Point
	if len(blocks) > 0 && blockWindowMatches(blocks, step) {
		// Project blocks into buckets; only the windows that align with step survive.
		buckets := projectBlocks(blocks, start, end, step)
		summary.Buckets = buckets
		summary.Sampled = sumCounts(buckets)
		// Carry the block at or before the query start forward so the leading
		// partial window has a seed value instead of an empty gap. The leading
		// block is absent when the query starts ahead of the series' first
		// recorded block, so guard the lookup before reading its value.
		if anchor := leadingBlock(blocks, int64(start)); anchor != nil {
			summary.Head = anchor.Last
		}
		v.metric.Inc(event.KindQuery)
		v.events.Publish(event.Event{Kind: event.KindQuery, ID: series, Note: series})
		return summary, nil
	}
	points, err = v.db.PointsInRange(ctx, series, int64(start), int64(end))
	if err != nil {
		return summary, err
	}
	summary.Buckets = agg.Downsample(points, start, end, step)
	summary.Sampled = sumCounts(summary.Buckets)
	v.metric.Inc(event.KindQuery)
	v.events.Publish(event.Event{Kind: event.KindQuery, ID: series, Note: series})
	return summary, nil
}

// ListSeries returns the registered series.
func (v *Vault) ListSeries(ctx context.Context) ([]types.Series, error) {
	return v.db.ListSeries(ctx)
}

// GetSeries returns one series.
func (v *Vault) GetSeries(ctx context.Context, name string) (types.Series, error) {
	return v.db.GetSeries(ctx, normalizeName(name))
}

// SeriesStats returns the per-series point/block counts for the ops page.
func (v *Vault) SeriesStats(ctx context.Context) ([]store.SeriesStat, error) {
	return v.db.SeriesStats(ctx)
}

func blockWindowMatches(blocks []types.RollupBlock, step int) bool {
	if len(blocks) == 0 {
		return false
	}
	for _, b := range blocks {
		if b.Window != step {
			return false
		}
	}
	return true
}

func projectBlocks(blocks []types.RollupBlock, start, end, step int) []types.Bucket {
	out := agg.Downsample(nil, start, end, step)
	index := map[int64]int{}
	for i := range out {
		index[out[i].Start] = i
	}
	for _, b := range blocks {
		if idx, ok := index[b.Start]; ok {
			out[idx] = mergeBucket(out[idx], b.ToBucket())
		}
	}
	return out
}

func mergeBucket(a, b types.Bucket) types.Bucket {
	if a.Count == 0 {
		return b
	}
	if b.Count == 0 {
		return a
	}
	a.Count += b.Count
	a.Sum += b.Sum
	if b.Min < a.Min {
		a.Min = b.Min
	}
	if b.Max > a.Max {
		a.Max = b.Max
	}
	a.Last = b.Last
	return a
}

func sumCounts(buckets []types.Bucket) int {
	var n int
	for _, b := range buckets {
		n += b.Count
	}
	return n
}

// leadingBlock returns the rollup block whose Start is the greatest value not
// exceeding start, so a block-served query can seed its leading partial
// window. Blocks come back from the store ordered by Start, so a binary search
// lands on the boundary directly. It returns nil when no block begins at or
// before start — for example when the query starts ahead of the series' first
// recorded block.
func leadingBlock(blocks []types.RollupBlock, start int64) *types.RollupBlock {
	idx := sort.Search(len(blocks), func(i int) bool { return blocks[i].Start > start })
	if idx == 0 {
		return nil
	}
	return &blocks[idx-1]
}
