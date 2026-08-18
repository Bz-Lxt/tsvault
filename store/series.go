package store

import (
	"context"

	"github.com/Bz-Lxt/tsvault/types"
)

// PutSeries upserts a series row.
func (db *DB) PutSeries(ctx context.Context, s types.Series) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO series(name,unit,retention_sec,step_sec,created,updated)
		VALUES(?,?,?,?,?,?)
		ON CONFLICT(name) DO UPDATE SET
			unit=excluded.unit, retention_sec=excluded.retention_sec,
			step_sec=excluded.step_sec, updated=excluded.updated`,
		s.Name, s.Unit, s.RetentionSec, s.StepSec, s.Created, s.Updated)
	return err
}

// GetSeries reads a single series by name.
func (db *DB) GetSeries(ctx context.Context, name string) (types.Series, error) {
	var s types.Series
	err := db.sql.QueryRowContext(ctx, `SELECT name,unit,retention_sec,step_sec,created,updated
		FROM series WHERE name=?`, name).Scan(
		&s.Name, &s.Unit, &s.RetentionSec, &s.StepSec, &s.Created, &s.Updated)
	if err == errNoRows {
		return s, types.ErrNotFound
	}
	return s, err
}

// ListSeries returns every registered series in name order.
func (db *DB) ListSeries(ctx context.Context) ([]types.Series, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT name,unit,retention_sec,step_sec,created,updated
		FROM series ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []types.Series
	for rows.Next() {
		var s types.Series
		if err := rows.Scan(&s.Name, &s.Unit, &s.RetentionSec, &s.StepSec, &s.Created, &s.Updated); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// CountSeries returns the number of registered series.
func (db *DB) CountSeries(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM series`).Scan(&n)
	return n, err
}

// DeleteSeries removes a series and its points/blocks. The engine calls this
// from Expire when retention clears an entire series.
func (db *DB) DeleteSeries(ctx context.Context, name string) error {
	if _, err := db.sql.ExecContext(ctx, `DELETE FROM points WHERE series=?`, name); err != nil {
		return err
	}
	if _, err := db.sql.ExecContext(ctx, `DELETE FROM blocks WHERE series=?`, name); err != nil {
		return err
	}
	_, err := db.sql.ExecContext(ctx, `DELETE FROM series WHERE name=?`, name)
	return err
}

// TouchSeries updates the series' updated column to stamp without changing policy.
func (db *DB) TouchSeries(ctx context.Context, name, stamp string) error {
	_, err := db.sql.ExecContext(ctx, `UPDATE series SET updated=? WHERE name=?`, stamp, name)
	return err
}
