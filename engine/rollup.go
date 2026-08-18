package engine

import (
	"context"

	"github.com/Bz-Lxt/tsvault/agg"
	"github.com/Bz-Lxt/tsvault/clock"
	"github.com/Bz-Lxt/tsvault/event"
	"github.com/Bz-Lxt/tsvault/idgen"
	"github.com/Bz-Lxt/tsvault/types"
	"github.com/Bz-Lxt/tsvault/wal"
)

// Rollup compresses the raw points of a series into aggregate blocks of width
// `window` seconds. Each window becomes one durable RollupBlock; the raw points
// in the rolled range are then expired so the store stays compact. The rollup
// itself is journaled so a kill mid-roll is recovered on the next open.
func (v *Vault) Rollup(ctx context.Context, series string, window int) (types.RollupAck, error) {
	ack := types.RollupAck{Series: normalizeName(series)}
	if err := ctx.Err(); err != nil {
		return ack, types.ErrCanceled
	}
	series = normalizeName(series)
	if !types.ValidSeriesName(series) {
		return ack, types.ErrInvalid
	}
	if window <= 0 {
		window = 300
	}
	ack.Window = window

	points, err := v.db.PointsInRange(ctx, series, 0, 0)
	if err != nil {
		return ack, err
	}
	if len(points) == 0 {
		return ack, types.ErrEmpty
	}

	// Derive the covered range from the actual points so Downsample emits a
	// real bucket grid instead of bailing on an empty (0,0) range.
	lo, hi := points[0].Ts, points[0].Ts
	for _, p := range points[1:] {
		if p.Ts < lo {
			lo = p.Ts
		}
		if p.Ts > hi {
			hi = p.Ts
		}
	}
	// Snap the high end up to the next window so the final bucket is included.
	buckets := agg.Downsample(points, int(lo), int(hi)+1, window)
	blocks := make([]types.RollupBlock, 0, len(buckets))
	folded := 0
	stamp := clock.Format(v.clock.Now())
	for _, b := range buckets {
		if b.Count == 0 {
			continue
		}
		blocks = append(blocks, agg.ToBlock(series, b, window, stamp))
		folded += b.Count
	}
	if len(blocks) == 0 {
		return ack, types.ErrEmpty
	}

	seq := v.wal.NextSeq()
	body, _ := encodeJSON(rollupPayload{Series: series, Window: window, Blocks: blocks})
	if err := v.wal.Append(wal.Record{Op: "rollup", Seq: seq, Body: body, Stamp: stamp}); err != nil {
		return ack, err
	}
	if _, err := v.db.PutBlocks(ctx, blocks); err != nil {
		return ack, err
	}
	_ = v.db.SetSeq(ctx, "rollup", seq)

	// Expire the raw points that were just rolled up. The aggregate blocks now
	// represent them. We keep the most recent window's raw points so the
	// "live" tail is still queryable at full resolution.
	keepAfter := blocks[len(blocks)-1].Start
	if n, err := v.db.DeletePointsBefore(ctx, series, keepAfter); err == nil {
		_ = n
	}

	ack.Blocks = len(blocks)
	ack.Folded = folded
	ack.Stamp = stamp
	v.metric.Add(event.KindRollup, int64(len(blocks)))
	v.events.Publish(event.Event{Kind: event.KindRollup, ID: idgen.Tag(series), Note: series})
	return ack, nil
}
