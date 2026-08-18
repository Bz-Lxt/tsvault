package engine

import (
	"context"
	"encoding/json"

	"github.com/Bz-Lxt/tsvault/clock"
	"github.com/Bz-Lxt/tsvault/event"
	"github.com/Bz-Lxt/tsvault/types"
	"github.com/Bz-Lxt/tsvault/wal"
)

// Restore explicitly replays the WAL into the store. Open already calls
// replay; this method is the public entry point for an operator who wants to
// re-converge after a suspected partial loss. It is idempotent: the store's
// content-addressed upserts collapse re-applied records onto the same rows.
func (v *Vault) Restore(ctx context.Context) (types.RestoreAck, error) {
	ack := types.RestoreAck{}
	if err := ctx.Err(); err != nil {
		return ack, types.ErrCanceled
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	recs, err := wal.ReplayFile(v.wal.Path())
	if err != nil {
		return ack, err
	}
	lastApplied, _ := v.db.Seq(ctx, "write")
	applied := 0
	points := 0
	for _, rec := range recs {
		if rec.Op != "write" {
			continue
		}
		if rec.Seq <= lastApplied {
			continue
		}
		var pw writePayload
		if err := json.Unmarshal(rec.Body, &pw); err != nil {
			return ack, err
		}
		n, err := v.db.PutPoints(ctx, pw.Series, pw.Points, rec.Seq, rec.Stamp)
		if err != nil {
			return ack, err
		}
		points += n
		applied++
		lastApplied = rec.Seq
		_ = v.db.SetSeq(ctx, "write", rec.Seq)
		ack.LastSeq = rec.Seq
	}
	ack.Records = applied
	ack.Points = points
	ack.Stamp = clock.Format(v.clock.Now())
	v.metric.Add(event.KindRestore, int64(applied))
	v.events.Publish(event.Event{Kind: event.KindRestore, Note: "restore"})
	return ack, nil
}
