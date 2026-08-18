package engine

import (
	"context"

	"github.com/Bz-Lxt/tsvault/clock"
	"github.com/Bz-Lxt/tsvault/event"
	"github.com/Bz-Lxt/tsvault/types"
)

// CreateSeries registers a series with an explicit policy. The HTTP layer
// calls this on POST /v1/series; Write also auto-registers on first write.
func (v *Vault) CreateSeries(ctx context.Context, s types.Series) (types.Series, error) {
	s = types.NormalizeSeries(s)
	if !types.ValidSeriesName(s.Name) {
		return s, types.ErrInvalid
	}
	if err := ctx.Err(); err != nil {
		return s, types.ErrCanceled
	}
	now := clock.Format(v.clock.Now())
	if s.Created == "" {
		s.Created = now
	}
	s.Updated = now
	if err := v.db.PutSeries(ctx, s); err != nil {
		return s, err
	}
	v.events.Publish(event.Event{Kind: "create", ID: s.Name, Note: s.Name})
	return s, nil
}

// DeleteSeries removes a series and all its points and blocks.
func (v *Vault) DeleteSeries(ctx context.Context, name string) error {
	name = normalizeName(name)
	if !types.ValidSeriesName(name) {
		return types.ErrInvalid
	}
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	if err := v.db.DeleteSeries(ctx, name); err != nil {
		return err
	}
	v.events.Publish(event.Event{Kind: "delete", ID: name, Note: name})
	return nil
}

// Checkpoint records the current Beijing time as a meta value so operators can
// see when the engine last accepted a mutating call.
func (v *Vault) Checkpoint(ctx context.Context) error {
	return v.db.SetMeta(ctx, "checkpoint", clock.Format(v.clock.Now()))
}

// MetaGet reads a meta key.
func (v *Vault) MetaGet(ctx context.Context, key string) (string, error) {
	return v.db.Meta(ctx, key)
}

// MetaSet writes a meta key/value.
func (v *Vault) MetaSet(ctx context.Context, key, value string) error {
	return v.db.SetMeta(ctx, key, value)
}
