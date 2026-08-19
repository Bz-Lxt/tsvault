package engine

import (
	"context"

	"github.com/Bz-Lxt/tsvault/types"
)

// The latest cache mirrors the most recently committed point per series so the
// /v1/series/{name}/latest endpoint answers without a store scan. The store
// remains the source of truth: a restart simply refills the cache on the next
// write, and a cold cache returns ErrNotFound rather than a stale value.

// updateLatest records the latest committed point for a series under the
// engine's write lock so concurrent writers cannot tear the map.
func (v *Vault) updateLatest(series string, p types.Point) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.latest == nil {
		v.latest = make(map[string]types.Point)
	}
	v.latest[series] = p
}

// latestSnapshot returns a point-in-time copy of the latest cache. It takes
// the read lock so it sees a consistent map while writers may be updating it.
func (v *Vault) latestSnapshot() map[string]types.Point {
	v.mu.RLock()
	defer v.mu.RUnlock()
	out := make(map[string]types.Point, len(v.latest))
	for k, p := range v.latest {
		out[k] = p
	}
	return out
}

// Latest returns the most recently committed point for series, or
// types.ErrNotFound when the series has no committed point cached.
func (v *Vault) Latest(ctx context.Context, series string) (types.Point, error) {
	series = normalizeName(series)
	if !types.ValidSeriesName(series) {
		return types.Point{}, types.ErrInvalid
	}
	if err := ctx.Err(); err != nil {
		return types.Point{}, types.ErrCanceled
	}
	// latestSnapshot takes the read lock itself and copies the map, so a
	// concurrent writer (updateLatest) cannot mutate it mid-read. Do NOT take
	// the write lock here first: sync.RWMutex is not reentrant, so acquiring
	// Lock and then RLock on the same goroutine self-deadlocks forever.
	snap := v.latestSnapshot()
	p, ok := snap[series]
	if !ok {
		return p, types.ErrNotFound
	}
	return p, nil
}
