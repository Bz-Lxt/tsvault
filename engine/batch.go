package engine

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/Bz-Lxt/tsvault/agg"
	"github.com/Bz-Lxt/tsvault/clock"
	"github.com/Bz-Lxt/tsvault/event"
	"github.com/Bz-Lxt/tsvault/idgen"
	"github.com/Bz-Lxt/tsvault/textutil"
	"github.com/Bz-Lxt/tsvault/types"
	"github.com/Bz-Lxt/tsvault/wal"
)

// BatchRequest bundles several series writes for one durable commit.
type BatchRequest struct {
	Series string        `json:"series"`
	Points []types.Point `json:"points"`
}

// BatchWrite applies many series in one journaled transaction. Each series in
// the batch gets its own frame; the journal records the whole batch under one
// sequence so recovery restores the whole batch atomically.
func (v *Vault) BatchWrite(ctx context.Context, batches []BatchRequest) ([]types.WriteAck, error) {
	if err := ctx.Err(); err != nil {
		return nil, types.ErrCanceled
	}
	if len(batches) == 0 {
		return nil, types.ErrEmpty
	}
	cleaned := make([]writePayload, 0, len(batches))
	for _, b := range batches {
		series := textutil.Lower(b.Series)
		if !types.ValidSeriesName(series) {
			return nil, types.ErrInvalid
		}
		if len(b.Points) == 0 {
			return nil, types.ErrEmpty
		}
		pts := make([]types.Point, 0, len(b.Points))
		for _, p := range b.Points {
			if p.Ts <= 0 {
				return nil, types.ErrInvalid
			}
			p.Series = series
			p.Tag = textutil.Clip(p.Tag, 64)
			pts = append(pts, p)
		}
		types.SortPoints(pts)
		cleaned = append(cleaned, writePayload{Series: series, Points: pts})
	}
	if !v.quota.Acquire() {
		return nil, types.ErrQuota
	}
	defer v.quota.Release()

	for _, pw := range cleaned {
		if err := v.ensureSeries(ctx, pw.Series); err != nil {
			return nil, err
		}
	}
	stamp := clock.Format(v.clock.Now())
	if err := ctx.Err(); err != nil {
		return nil, types.ErrCanceled
	}
	seq := v.wal.NextSeq()
	acks := make([]types.WriteAck, 0, len(cleaned))
	for _, pw := range cleaned {
		body, _ := wal.PayloadBytes(pw)
		if err := v.wal.Append(wal.Record{Op: "write", Seq: seq, Body: body, Stamp: stamp}); err != nil {
			return acks, err
		}
		n, _ := v.db.PutPoints(ctx, pw.Series, pw.Points, seq, stamp)
		_ = v.db.TouchSeries(ctx, pw.Series, stamp)
		v.metric.Add(event.KindWrite, int64(len(pw.Points)))
		v.events.Publish(event.Event{Kind: event.KindWrite, ID: idgen.Tag(pw.Series), Note: pw.Series})
		acks = append(acks, types.WriteAck{Series: pw.Series, Seq: seq, Count: n, Stamp: stamp})
	}
	_ = v.db.SetSeq(ctx, "write", seq)
	return acks, nil
}

// ExportBundle is the portable snapshot the Export method emits.
type ExportBundle struct {
	Series []types.Series       `json:"series"`
	Points map[string][]types.Point `json:"points"`
	Stamp  string               `json:"stamp"`
}

// Export returns the full contents of the vault as a JSON-serializable bundle.
// It is the "everything out" path an operator uses for backups.
func (v *Vault) Export(ctx context.Context) (ExportBundle, error) {
	bundle := ExportBundle{Points: map[string][]types.Point{}, Stamp: clock.Format(v.clock.Now())}
	series, err := v.db.ListSeries(ctx)
	if err != nil {
		return bundle, err
	}
	bundle.Series = series
	for _, s := range series {
		pts, err := v.db.PointsInRange(ctx, s.Name, 0, 0)
		if err != nil {
			return bundle, err
		}
		bundle.Points[s.Name] = pts
	}
	return bundle, nil
}

// ExportJSON returns Export as a JSON byte slice.
func (v *Vault) ExportJSON(ctx context.Context) ([]byte, error) {
	bundle, err := v.Export(ctx)
	if err != nil {
		return nil, err
	}
	return json.Marshal(bundle)
}

// Compact trims the journal to records at or above the engine's current
// high-water mark. It is a maintenance call; it does not touch the store.
func (v *Vault) Compact(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	seq := v.wal.Seq()
	if seq == 0 {
		return nil
	}
	return v.wal.TruncatePrefix(seq)
}

// Describe returns a human-readable one-line status for a series.
func (v *Vault) Describe(ctx context.Context, name string) (string, error) {
	s, err := v.db.GetSeries(ctx, normalizeName(name))
	if err != nil {
		return "", err
	}
	pts, _ := v.db.CountPoints(ctx, s.Name)
	blks, _ := v.db.CountBlocks(ctx, s.Name)
	var b strings.Builder
	b.WriteString(s.Name)
	b.WriteString(" unit=")
	b.WriteString(s.Unit)
	b.WriteString(" step=")
	b.WriteString(itoa(s.StepSec))
	b.WriteString(" points=")
	b.WriteString(itoa(pts))
	b.WriteString(" blocks=")
	b.WriteString(itoa(blks))
	return b.String(), nil
}

// itoa is a small dependency-free int-to-string used by Describe.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	buf := [20]byte{}
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// Percentile returns the p-th percentile of a series' raw values in [start,end).
// p is clamped to [0,100]. It is the analytical helper the ops page renders as
// a "p95" tile.
func (v *Vault) Percentile(ctx context.Context, series string, start, end int, p float64) (float64, error) {
	series = normalizeName(series)
	if !types.ValidSeriesName(series) {
		return 0, types.ErrInvalid
	}
	pts, err := v.db.PointsInRange(ctx, series, int64(start), int64(end))
	if err != nil {
		return 0, err
	}
	if len(pts) == 0 {
		return 0, types.ErrEmpty
	}
	return agg.Percentile(pts, p), nil
}
