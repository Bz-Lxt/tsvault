package store

import "context"

// RecentPoints returns the last n raw points across all series, newest first.
// The ops page renders this as the "recent activity" view.
func (db *DB) RecentPoints(ctx context.Context, limit int) ([]RecentRow, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT series,ts,value,tag,status,created
		FROM points ORDER BY created DESC, ts DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RecentRow
	for rows.Next() {
		var r RecentRow
		if err := rows.Scan(&r.Series, &r.Ts, &r.Value, &r.Tag, &r.Status, &r.Created); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// RecentRow is the denormalized row the ops page renders.
type RecentRow struct {
	Series  string  `json:"series"`
	Ts      int64   `json:"ts"`
	Value   float64 `json:"value"`
	Tag     string  `json:"tag,omitempty"`
	Status  string  `json:"status"`
	Created string `json:"created"`
}

// RecentErrors returns the last n points whose status is not "written",
// i.e. the ones the engine could not fully commit.
func (db *DB) RecentErrors(ctx context.Context, limit int) ([]RecentRow, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := db.sql.QueryContext(ctx, `SELECT series,ts,value,tag,status,created
		FROM points WHERE status!=? ORDER BY created DESC, ts DESC LIMIT ?`,
		"written", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RecentRow
	for rows.Next() {
		var r RecentRow
		if err := rows.Scan(&r.Series, &r.Ts, &r.Value, &r.Tag, &r.Status, &r.Created); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// SeriesStats returns per-series point and block counts.
func (db *DB) SeriesStats(ctx context.Context) ([]SeriesStat, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT name,
		(SELECT COUNT(1) FROM points WHERE points.series=series.name),
		(SELECT COUNT(1) FROM blocks WHERE blocks.series=series.name),
		(SELECT COALESCE(MIN(ts),0) FROM points WHERE points.series=series.name),
		(SELECT COALESCE(MAX(ts),0) FROM points WHERE points.series=series.name)
		FROM series ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SeriesStat
	for rows.Next() {
		var s SeriesStat
		if err := rows.Scan(&s.Name, &s.Points, &s.Blocks, &s.First, &s.Last); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// SeriesStat is the per-series summary the list view renders.
type SeriesStat struct {
	Name   string `json:"name"`
	Points int    `json:"points"`
	Blocks int    `json:"blocks"`
	First  int64  `json:"first"`
	Last   int64  `json:"last"`
}
