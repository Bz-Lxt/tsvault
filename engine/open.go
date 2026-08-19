package engine

import (
	"context"
	"encoding/json"
	"path/filepath"
	"sync"

	"github.com/Bz-Lxt/tsvault/clock"
	"github.com/Bz-Lxt/tsvault/config"
	"github.com/Bz-Lxt/tsvault/event"
	"github.com/Bz-Lxt/tsvault/metric"
	"github.com/Bz-Lxt/tsvault/quota"
	"github.com/Bz-Lxt/tsvault/store"
	"github.com/Bz-Lxt/tsvault/types"
	"github.com/Bz-Lxt/tsvault/wal"
)

// Vault is the time-series engine. It coordinates the SQLite store, the journal
// WAL, and the in-memory metric/event state. All public methods are safe for
// concurrent use: writes take an exclusive lock, reads take a shared lock.
type Vault struct {
	mu     sync.RWMutex
	cfg    config.Config
	db     *store.DB
	wal    *wal.Journal
	clock  clock.Clock
	quota  *quota.Counter
	metric *metric.Counters
	events *event.Bus
	latest map[string]types.Point
}

// Open creates or opens the vault in cfg.Dir, applying the schema and replaying
// the WAL so the last successful commit is visible before the first request.
func Open(cfg config.Config) (*Vault, error) {
	cfg, err := config.Normalize(cfg)
	if err != nil {
		return nil, err
	}
	clk := clock.Beijing{}
	db, err := store.Open(filepath.Join(cfg.Dir, "series.sqlite"), clk)
	if err != nil {
		return nil, err
	}
	j, err := wal.Open(filepath.Join(cfg.Dir, "journal.wal"))
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	v := &Vault{
		cfg: cfg, db: db, wal: j, clock: clk,
		quota: quota.New(8192), metric: metric.New(), events: event.New(256),
		latest: make(map[string]types.Point),
	}
	if err := v.replay(context.Background()); err != nil {
		_ = v.Close()
		return nil, err
	}
	v.metric.Inc(event.KindOpen)
	return v, nil
}

// Close releases the store and journal. It is idempotent.
func (v *Vault) Close() error {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.metric.Inc(event.KindClose)
	_ = v.wal.Close()
	return v.db.Close()
}

// Config returns the normalized config.
func (v *Vault) Config() config.Config { return v.cfg }

// Clock returns the configured clock.
func (v *Vault) Clock() clock.Clock { return v.clock }

// Stats returns a snapshot of the engine counters.
func (v *Vault) Stats() map[string]int64 { return v.metric.Snapshot() }

// Events returns the recent engine events in publish order.
func (v *Vault) Events() []event.Event { return v.events.List() }

// replay re-applies journaled writes the store may have missed. A write is
// committed once it is in the journal; the store mutation that follows can be
// lost to a kill. Replay reads "write" records past the store's recorded
// sequence and re-inserts their points, making the last commit visible.
func (v *Vault) replay(ctx context.Context) error {
	recs, err := wal.ReplayFile(v.wal.Path())
	if err != nil {
		return err
	}
	lastApplied, _ := v.db.Seq(ctx, "write")
	for _, rec := range recs {
		if rec.Op != "write" && rec.Op != "rollup" {
			continue
		}
		if rec.Seq <= lastApplied {
			continue
		}
		if err := v.applyRecord(ctx, rec); err != nil {
			return err
		}
		if err := v.db.SetSeq(ctx, rec.Op, rec.Seq); err != nil {
			return err
		}
	}
	return nil
}

// applyRecord applies one journal record to the store. It is idempotent: the
// store's content-addressed upserts collapse re-applied records onto the same
// rows, so a replay after a partial crash does not duplicate data.
func (v *Vault) applyRecord(ctx context.Context, rec wal.Record) error {
	switch rec.Op {
	case "write":
		var pw writePayload
		if err := json.Unmarshal(rec.Body, &pw); err != nil {
			return err
		}
		if _, err := v.db.PutPoints(ctx, pw.Series, pw.Points, rec.Seq, rec.Stamp); err != nil {
			return err
		}
		if pw.Series != "" {
			if err := v.db.TouchSeries(ctx, pw.Series, rec.Stamp); err != nil {
				return err
			}
		}
	case "rollup":
		var rw rollupPayload
		if err := json.Unmarshal(rec.Body, &rw); err != nil {
			return err
		}
		if _, err := v.db.PutBlocks(ctx, rw.Blocks); err != nil {
			return err
		}
	}
	return nil
}

// writePayload is the journaled body of a Write call.
type writePayload struct {
	Series string        `json:"series"`
	Points []types.Point `json:"points"`
}

// rollupPayload is the journaled body of a Rollup call.
type rollupPayload struct {
	Series string              `json:"series"`
	Window int                 `json:"window"`
	Blocks []types.RollupBlock `json:"blocks"`
}
