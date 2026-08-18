package store

import (
	"context"

	"github.com/Bz-Lxt/tsvault/idgen"
	"github.com/Bz-Lxt/tsvault/types"
)

// PutPoint upserts a single point. The id is content-addressed so a replayed
// write collapses onto the same row instead of duplicating.
func (db *DB) PutPoint(ctx context.Context, p types.Point, seq uint64, created string) error {
	if p.Series == "" {
		return types.ErrInvalid
	}
	id := idgen.ForPoint(p.Series, p.Ts, p.Value)
	_, err := db.sql.ExecContext(ctx, `INSERT INTO points(id,series,ts,value,tag,status,seq,created)
		VALUES(?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET
			value=excluded.value, tag=excluded.tag, status=excluded.status, seq=excluded.seq`,
		id, p.Series, p.Ts, p.Value, p.Tag, types.StatusWritten, seq, created)
	return err
}

// PutPoints upserts many points in one transaction. It returns the number of
// rows actually changed (newly inserted, since updates are idempotent no-ops
// for content-addressed ids).
func (db *DB) PutPoints(ctx context.Context, series string, points []types.Point, seq uint64, created string) (int, error) {
	if series == "" {
		return 0, types.ErrInvalid
	}
	if len(points) == 0 {
		return 0, nil
	}
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO points(id,series,ts,value,tag,status,seq,created)
		VALUES(?,?,?,?,?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET
			value=excluded.value, tag=excluded.tag, status=excluded.status, seq=excluded.seq`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()
	count := 0
	for _, p := range points {
		p.Series = series
		id := idgen.ForPoint(p.Series, p.Ts, p.Value)
		res, err := stmt.ExecContext(ctx, id, p.Series, p.Ts, p.Value, p.Tag, types.StatusWritten, seq, created)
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

// GetPoint returns one point by content id.
func (db *DB) GetPoint(ctx context.Context, id string) (types.Point, string, error) {
	var p types.Point
	var status string
	err := db.sql.QueryRowContext(ctx, `SELECT series,ts,value,tag,status FROM points WHERE id=?`, id).
		Scan(&p.Series, &p.Ts, &p.Value, &p.Tag, &status)
	if err == errNoRows {
		return p, "", types.ErrNotFound
	}
	return p, status, err
}

// PointsInRange returns raw points for a series in [start,end) ordered by ts.
func (db *DB) PointsInRange(ctx context.Context, series string, start, end int64) ([]types.Point, error) {
	q := `SELECT series,ts,value,tag FROM points WHERE series=?`
	args := []any{series}
	if end > 0 {
		q += ` AND ts>=? AND ts<?`
		args = append(args, start, end)
	} else {
		q += ` AND ts>=?`
		args = append(args, start)
	}
	q += ` ORDER BY ts`
	rows, err := db.sql.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Point
	for rows.Next() {
		var p types.Point
		if err := rows.Scan(&p.Series, &p.Ts, &p.Value, &p.Tag); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// CountPoints reports the number of raw points for a series.
func (db *DB) CountPoints(ctx context.Context, series string) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM points WHERE series=?`, series).Scan(&n)
	return n, err
}

// DeletePointsBefore removes raw points older than before for a series.
func (db *DB) DeletePointsBefore(ctx context.Context, series string, before int64) (int, error) {
	res, err := db.sql.ExecContext(ctx, `DELETE FROM points WHERE series=? AND ts<?`, series, before)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

// DeleteAllPointsBefore removes raw points across all series older than before.
func (db *DB) DeleteAllPointsBefore(ctx context.Context, before int64) (int, error) {
	res, err := db.sql.ExecContext(ctx, `DELETE FROM points WHERE ts<?`, before)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}
