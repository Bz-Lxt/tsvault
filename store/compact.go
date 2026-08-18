package store

import (
	"context"
	"fmt"

	"github.com/Bz-Lxt/tsvault/types"
)

// BlockSummary is the per-window aggregate the compact step emits.
type BlockSummary struct {
	Window int
	Count  int
	Blocks int
}

// CompactBlocks merges adjacent rollup blocks of the same window into wider
// ones, reducing block count. It reads the existing blocks, coalesces runs
// with matching end==next start, and rewrites them in one transaction. The
// raw points are untouched.
func (db *DB) CompactBlocks(ctx context.Context, series string, window int) (BlockSummary, error) {
	s := BlockSummary{Window: window}
	blocks, err := db.BlocksInRange(ctx, series, 0, 0)
	if err != nil {
		return s, err
	}
	if len(blocks) == 0 {
		return s, types.ErrEmpty
	}
	coalesced := coalesceBlocks(blocks, window)
	s.Blocks = len(coalesced)
	for _, b := range coalesced {
		s.Count += b.Count
	}
	// Rewrite: delete old blocks for the series+window, then insert coalesced.
	if _, err := db.sql.ExecContext(ctx, `DELETE FROM blocks WHERE series=? AND window=?`, series, window); err != nil {
		return s, err
	}
	if _, err := db.PutBlocks(ctx, coalesced); err != nil {
		return s, err
	}
	return s, nil
}

func coalesceBlocks(blocks []types.RollupBlock, window int) []types.RollupBlock {
	out := make([]types.RollupBlock, 0, len(blocks))
	cur := blocks[0]
	for i := 1; i < len(blocks); i++ {
		b := blocks[i]
		if b.Start == cur.End && b.Window == cur.Window {
			cur = mergeBlock(cur, b)
			continue
		}
		out = append(out, cur)
		cur = b
	}
	out = append(out, cur)
	return out
}

func mergeBlock(a, b types.RollupBlock) types.RollupBlock {
	if a.Count == 0 {
		return b
	}
	out := types.RollupBlock{
		Series: a.Series, Start: a.Start, End: b.End, Window: a.Window,
		Count: a.Count + b.Count, Sum: a.Sum + b.Sum,
		First: a.First, Last: b.Last, Stamp: b.Stamp,
	}
	if b.Min < a.Min {
		out.Min = b.Min
	} else {
		out.Min = a.Min
	}
	if b.Max > a.Max {
		out.Max = b.Max
	} else {
		out.Max = a.Max
	}
	return out
}

// SeriesRetentionScan returns the (name, cutoff) pairs for series that have a
// retention policy, so Expire can sweep them per-series.
func (db *DB) SeriesRetentionScan(ctx context.Context, nowUnix int64) ([]RetentionRow, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT name,retention_sec FROM series WHERE retention_sec>0`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RetentionRow
	for rows.Next() {
		var name string
		var retention int64
		if err := rows.Scan(&name, &retention); err != nil {
			return nil, err
		}
		out = append(out, RetentionRow{Name: name, Before: nowUnix - retention})
	}
	return out, rows.Err()
}

// RetentionRow pairs a series name with its expire cutoff.
type RetentionRow struct {
	Name   string
	Before int64
}

// ApplyRetention expires points and blocks older than each series' cutoff. It
// returns the total dropped.
func (db *DB) ApplyRetention(ctx context.Context, nowUnix int64) (int, error) {
	rows, err := db.SeriesRetentionScan(ctx, nowUnix)
	if err != nil {
		return 0, err
	}
	dropped := 0
	for _, r := range rows {
		n, err := db.DeletePointsBefore(ctx, r.Name, r.Before)
		if err != nil {
			return dropped, err
		}
		dropped += n
		m, err := db.DeleteBlocksBefore(ctx, r.Name, r.Before)
		if err != nil {
			return dropped, err
		}
		dropped += m
	}
	return dropped, nil
}

// DescribeTable returns a one-line row count for a table.
func (db *DB) DescribeTable(ctx context.Context, table string) (string, error) {
	var n int
	if err := db.sql.QueryRowContext(ctx, fmt.Sprintf(`SELECT COUNT(1) FROM %s`, table)).Scan(&n); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s=%d", table, n), nil
}

// MaxSeq returns the highest seq column value in the points table.
func (db *DB) MaxSeq(ctx context.Context) (uint64, error) {
	var n int64
	err := db.sql.QueryRowContext(ctx, `SELECT COALESCE(MAX(seq),0) FROM points`).Scan(&n)
	return uint64(n), err
}

// PointCountByStatus returns the count of points grouped by status.
func (db *DB) PointCountByStatus(ctx context.Context) (map[string]int, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT status, COUNT(1) FROM points GROUP BY status`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var s string
		var n int
		if err := rows.Scan(&s, &n); err != nil {
			return nil, err
		}
		out[s] = n
	}
	return out, rows.Err()
}
