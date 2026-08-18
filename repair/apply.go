package repair

import (
	"context"
	"encoding/json"

	"github.com/Bz-Lxt/tsvault/types"
	"github.com/Bz-Lxt/tsvault/wal"
)

// ApplyWriteRecord is the idempotent applier for "write" records. It re-inserts
// the points under their content-addressed ids so a re-apply never duplicates.
func ApplyWriteRecord(db PointStore, rec wal.Record) error {
	var pw struct {
		Series string        `json:"series"`
		Points []types.Point `json:"points"`
	}
	if err := json.Unmarshal(rec.Body, &pw); err != nil {
		return err
	}
	_, err := db.PutPoints(context.Background(), pw.Series, pw.Points, rec.Seq, rec.Stamp)
	return err
}

// ApplyRollupRecord is the applier for "rollup" records.
func ApplyRollupRecord(db BlockStore, rec wal.Record) error {
	var rw struct {
		Series string              `json:"series"`
		Window int                 `json:"window"`
		Blocks []types.RollupBlock `json:"blocks"`
	}
	if err := json.Unmarshal(rec.Body, &rw); err != nil {
		return err
	}
	_, err := db.PutBlocks(context.Background(), rw.Blocks)
	return err
}

// PointStore is the subset of *store.DB repair needs to apply write records.
// Narrowing the interface keeps repair testable without a real SQLite file.
type PointStore interface {
	PutPoints(ctx context.Context, series string, points []types.Point, seq uint64, created string) (int, error)
}

// BlockStore is the subset of *store.DB repair needs to apply rollup records.
type BlockStore interface {
	PutBlocks(ctx context.Context, blocks []types.RollupBlock) (int, error)
}

// Dispatch picks the applier for a record's op and runs it against the given
// stores. Unknown ops are ignored.
func Dispatch(ps PointStore, bs BlockStore, rec wal.Record) error {
	switch rec.Op {
	case "write":
		return ApplyWriteRecord(ps, rec)
	case "rollup":
		return ApplyRollupRecord(bs, rec)
	default:
		return nil
	}
}
