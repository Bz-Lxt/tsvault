package store

import "context"

// PointCursor streams points for a series in timestamp order. It pages
// internally so a query over millions of points does not load them all at
// once.
type PointCursor struct {
	db      *DB
	series  string
	start   int64
	end     int64
	page    int
	offset  int
	done    bool
	current []recentPoint
}

type recentPoint struct {
	Ts    int64
	Value float64
	Tag   string
}

// NewPointCursor builds a cursor over [start,end) for series.
func (db *DB) NewPointCursor(series string, start, end int64, pageSize int) *PointCursor {
	if pageSize <= 0 {
		pageSize = 1000
	}
	return &PointCursor{db: db, series: series, start: start, end: end, page: pageSize}
}

// Next loads the next page. It returns false when the cursor is exhausted.
func (c *PointCursor) Next(ctx context.Context) (bool, error) {
	if c.done {
		return false, nil
	}
	q := `SELECT ts,value,tag FROM points WHERE series=?`
	args := []any{c.series}
	if c.end > 0 {
		q += ` AND ts>=? AND ts<?`
		args = append(args, c.start, c.end)
	} else {
		q += ` AND ts>=?`
		args = append(args, c.start)
	}
	q += ` ORDER BY ts LIMIT ? OFFSET ?`
	args = append(args, c.page, c.offset)
	rows, err := c.db.sql.QueryContext(ctx, q, args...)
	if err != nil {
		return false, err
	}
	c.current = c.current[:0]
	for rows.Next() {
		var p recentPoint
		if err := rows.Scan(&p.Ts, &p.Value, &p.Tag); err != nil {
			rows.Close()
			return false, err
		}
		c.current = append(c.current, p)
	}
	rows.Close()
	if len(c.current) == 0 {
		c.done = true
		return false, nil
	}
	c.offset += len(c.current)
	if len(c.current) < c.page {
		c.done = true
	}
	return true, nil
}

// Page returns the most recently loaded page.
func (c *PointCursor) Page() []recentPoint { return c.current }

// Close marks the cursor done.
func (c *PointCursor) Close() { c.done = true }

// Vacuum reclaims free space in the SQLite file. It is a maintenance call the
// engine exposes after large Expire runs.
func (db *DB) Vacuum(ctx context.Context) error {
	_, err := db.sql.ExecContext(ctx, `VACUUM`)
	return err
}

// IntegrityCheck runs PRAGMA integrity_check and returns the result lines.
func (db *DB) IntegrityCheck(ctx context.Context) ([]string, error) {
	rows, err := db.sql.QueryContext(ctx, `PRAGMA integrity_check`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// TableCounts returns row counts for each managed table.
func (db *DB) TableCounts(ctx context.Context) (map[string]int, error) {
	out := map[string]int{}
	for _, t := range []string{"meta", "series", "points", "blocks", "journal_seq"} {
		var n int
		if err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM `+t).Scan(&n); err != nil {
			return nil, err
		}
		out[t] = n
	}
	return out, nil
}

// MinMaxTS returns the (min,max) timestamp for a series' raw points.
func (db *DB) MinMaxTS(ctx context.Context, series string) (int64, int64, error) {
	var minTS, maxTS int64
	err := db.sql.QueryRowContext(ctx,
		`SELECT COALESCE(MIN(ts),0), COALESCE(MAX(ts),0) FROM points WHERE series=?`,
		series).Scan(&minTS, &maxTS)
	return minTS, maxTS, err
}

// SumValue returns the sum of values for a series in [start,end).
func (db *DB) SumValue(ctx context.Context, series string, start, end int64) (float64, error) {
	var sum float64
	q := `SELECT COALESCE(SUM(value),0) FROM points WHERE series=? AND ts>=?`
	args := []any{series, start}
	if end > 0 {
		q += ` AND ts<?`
		args = append(args, end)
	}
	err := db.sql.QueryRowContext(ctx, q, args...).Scan(&sum)
	return sum, err
}

// AvgValue returns the average value for a series in [start,end).
func (db *DB) AvgValue(ctx context.Context, series string, start, end int64) (float64, error) {
	var avg float64
	q := `SELECT COALESCE(AVG(value),0) FROM points WHERE series=? AND ts>=?`
	args := []any{series, start}
	if end > 0 {
		q += ` AND ts<?`
		args = append(args, end)
	}
	err := db.sql.QueryRowContext(ctx, q, args...).Scan(&avg)
	return avg, err
}

// ListTags returns the distinct tags seen for a series.
func (db *DB) ListTags(ctx context.Context, series string) ([]string, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT DISTINCT tag FROM points WHERE series=? AND tag!='' ORDER BY tag`, series)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// PointsByTag returns raw points for a series+tag in [start,end).
func (db *DB) PointsByTag(ctx context.Context, series, tag string, start, end int64) ([]recentPoint, error) {
	q := `SELECT ts,value,tag FROM points WHERE series=? AND tag=? AND ts>=?`
	args := []any{series, tag, start}
	if end > 0 {
		q += ` AND ts<?`
		args = append(args, end)
	}
	q += ` ORDER BY ts`
	rows, err := db.sql.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []recentPoint
	for rows.Next() {
		var p recentPoint
		if err := rows.Scan(&p.Ts, &p.Value, &p.Tag); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
