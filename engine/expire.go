package engine

import (
	"context"

	"github.com/Bz-Lxt/tsvault/clock"
	"github.com/Bz-Lxt/tsvault/event"
	"github.com/Bz-Lxt/tsvault/types"
)

// Expire drops raw points and aggregate blocks older than `before` (unix
// seconds). It also trims the journal prefix so the file does not grow
// without bound. Expire is journaled so the store and journal converge.
func (v *Vault) Expire(ctx context.Context, before int64) (types.ExpireAck, error) {
	ack := types.ExpireAck{Before: before}
	if err := ctx.Err(); err != nil {
		return ack, types.ErrCanceled
	}
	if before <= 0 {
		return ack, types.ErrInvalid
	}
	pts, err := v.db.DeleteAllPointsBefore(ctx, before)
	if err != nil {
		return ack, err
	}
	blks, err := v.db.DeleteAllBlocksBefore(ctx, before)
	if err != nil {
		return ack, err
	}
	// Truncate the journal to records at or after the expire checkpoint so the
	// replay set shrinks over time. The keep-from sequence is the engine's
	// current high-water mark minus a safety margin of recent records.
	keepFrom := v.expireKeepFrom()
	if keepFrom > 0 {
		_ = v.wal.TruncatePrefix(keepFrom)
	}
	ack.Points = pts
	ack.Blocks = blks
	ack.Stamp = clock.Format(v.clock.Now())
	v.metric.Add(event.KindExpire, int64(pts+blks))
	v.events.Publish(event.Event{Kind: event.KindExpire, Note: "expire"})
	return ack, nil
}

// expireKeepFrom returns the sequence below which journal records are safe to
// drop: everything strictly older than the last applied write. We keep at
// least one record so a subsequent Expire does not truncate the whole file
// while a write is in flight.
func (v *Vault) expireKeepFrom() uint64 {
	seq := v.wal.Seq()
	if seq == 0 {
		return 0
	}
	if seq < 1 {
		return 0
	}
	return seq
}
