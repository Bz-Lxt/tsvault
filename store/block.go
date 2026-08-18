package store

import (
	"context"

	"github.com/Bz-Lxt/tsvault/idgen"
	"github.com/Bz-Lxt/tsvault/types"
)

// PutBlock upserts a rollup block. The id is content-addressed over
// (series, start, window) so re-rolling the same window is idempotent.
func (db *DB) PutBlock(ctx context.Context, b types.RollupBlock) error {
	if b.Series == "" {
		return types.ErrInvalid
	}
	id := idgen.ForPoint(b.Series, b.Start, float64(b.Window))
	_, err := db.sql.ExecContext(ctx, `INSERT INTO blocks(id,series,start_ts,end_ts,window,count,sum,min,max,first,last,stamp)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET
			count=excluded.count, sum=excluded.sum, min=excluded.min, max=excluded.max,
			first=excluded.first, last=excluded.last, stamp=excluded.stamp`,
		id, b.Series, b.Start, b.End, b.Window, b.Count, b.Sum, b.Min, b.Max, b.First, b.Last, b.Stamp)
	return err
}

// PutBlocks upserts many blocks in one transaction.
func (db *DB) PutBlocks(ctx context.Context, blocks []types.RollupBlock) (int, error) {
	if len(blocks) == 0 {
		return 0, nil
	}
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO blocks(id,series,start_ts,end_ts,window,count,sum,min,max,first,last,stamp)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET
			count=excluded.count, sum=excluded.sum, min=excluded.min, max=excluded.max,
			first=excluded.first, last=excluded.last, stamp=excluded.stamp`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	count := 0
	for _, b := range blocks {
		if b.Series == "" {
			continue
		}
		id := idgen.ForPoint(b.Series, b.Start, float64(b.Window))
		res, err := stmt.ExecContext(ctx, id, b.Series, b.Start, b.End, b.Window, b.Count, b.Sum, b.Min, b.Max, b.First, b.Last, b.Stamp)
		if err != nil {
			return count, err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			count++
		}
	}
	if err := tx.Commit(); err != nil {
		return count, err
	}
	return count, nil
}

// BlocksInRange returns rollup blocks for a series in [start,end) ordered by start.
func (db *DB) BlocksInRange(ctx context.Context, series string, start, end int64) ([]types.RollupBlock, error) {
	q := `SELECT series,start_ts,end_ts,window,count,sum,min,max,first,last,stamp FROM blocks WHERE series=?`
	args := []any{series}
	if end > 0 {
		q += ` AND start_ts>=? AND start_ts<?`
		args = append(args, start, end)
	} else {
		q += ` AND start_ts>=?`
		args = append(args, start)
	}
	q += ` ORDER BY start_ts`
	rows, err := db.sql.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.RollupBlock
	for rows.Next() {
		var b types.RollupBlock
		if err := rows.Scan(&b.Series, &b.Start, &b.End, &b.Window, &b.Count, &b.Sum, &b.Min, &b.Max, &b.First, &b.Last, &b.Stamp); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// CountBlocks reports the number of rollup blocks for a series.
func (db *DB) CountBlocks(ctx context.Context, series string) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM blocks WHERE series=?`, series).Scan(&n)
	return n, err
}

// DeleteBlocksBefore removes rollup blocks older than before for a series.
func (db *DB) DeleteBlocksBefore(ctx context.Context, series string, before int64) (int, error) {
	res, err := db.sql.ExecContext(ctx, `DELETE FROM blocks WHERE series=? AND end_ts<?`, series, before)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

// DeleteAllBlocksBefore removes rollup blocks across all series older than before.
func (db *DB) DeleteAllBlocksBefore(ctx context.Context, before int64) (int, error) {
	res, err := db.sql.ExecContext(ctx, `DELETE FROM blocks WHERE end_ts<?`, before)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}
