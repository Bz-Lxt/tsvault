package engine

import (
	"context"

	"github.com/Bz-Lxt/tsvault/clock"
	"github.com/Bz-Lxt/tsvault/event"
	"github.com/Bz-Lxt/tsvault/idgen"
	"github.com/Bz-Lxt/tsvault/textutil"
	"github.com/Bz-Lxt/tsvault/types"
	"github.com/Bz-Lxt/tsvault/wal"
)

// Write appends points to a series. A point is durable the moment its frame is
// fsynced to the journal; the subsequent store mutation is recovered by
// replay if the process is killed before it lands. A canceled context returns
// ErrCanceled before any journal append, so no half-committed record survives.
func (v *Vault) Write(ctx context.Context, series string, points []types.Point) (types.WriteAck, error) {
	ack := types.WriteAck{Series: series}
	if err := ctx.Err(); err != nil {
		return ack, types.ErrCanceled
	}
	series = textutil.Lower(series)
	if !types.ValidSeriesName(series) {
		return ack, types.ErrInvalid
	}
	if len(points) == 0 {
		return ack, types.ErrEmpty
	}
	clean := make([]types.Point, 0, len(points))
	for _, p := range points {
		if p.Ts <= 0 {
			return ack, types.ErrInvalid
		}
		p.Series = series
		p.Tag = textutil.Clip(p.Tag, 64)
		clean = append(clean, p)
	}
	types.SortPoints(clean)
	if !v.quota.Acquire() {
		return ack, types.ErrQuota
	}
	defer v.quota.Release()

	// Register the series row so it is listed even before the first query.
	if err := v.ensureSeries(ctx, series); err != nil {
		return ack, err
	}
	stamp := clock.Format(v.clock.Now())
	// Re-check the context immediately before the durability point: a context
	// that was canceled while we were validating must not produce a record.
	if err := ctx.Err(); err != nil {
		return ack, types.ErrCanceled
	}
	seq := v.wal.NextSeq()
	body, _ := encodeJSON(writePayload{Series: series, Points: clean})
	if err := v.wal.Append(wal.Record{Op: "write", Seq: seq, Body: body, Stamp: stamp}); err != nil {
		return ack, err
	}
	// The commit is durable now. Apply to the store; a failure here is not a
	// data loss because replay will re-apply on the next open.
	_, _ = v.db.PutPoints(ctx, series, clean, seq, stamp)
	_ = v.db.TouchSeries(ctx, series, stamp)
	_ = v.db.SetSeq(ctx, "write", seq)

	// Mirror the highest-timestamp point into the live cache so the latest
	// endpoint can answer without a store scan. The slice is sorted by ts.
	if len(clean) > 0 {
		v.updateLatest(series, clean[len(clean)-1])
	}

	v.metric.Add(event.KindWrite, int64(len(clean)))
	v.events.Publish(event.Event{Kind: event.KindWrite, ID: idgen.Tag(series), Note: series})
	ack.Seq = seq
	ack.Count = len(clean)
	ack.Stamp = stamp
	return ack, nil
}

// ensureSeries creates the series row if it does not yet exist so a Write to a
// new name does not require a separate create call.
func (v *Vault) ensureSeries(ctx context.Context, name string) error {
	if name == "" {
		return types.ErrInvalid
	}
	now := clock.Format(v.clock.Now())
	s := types.Series{Name: name, Unit: "count", StepSec: 60, Created: now, Updated: now}
	return v.db.PutSeries(ctx, s)
}

func encodeJSON(v any) ([]byte, error) {
	return wal.PayloadBytes(v)
}
