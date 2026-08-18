package store

import (
	"context"
	"database/sql"
)

// errNoRows is a local alias so the per-entity files can compare against
// sql.ErrNoRows without each importing database/sql only for the sentinel.
var errNoRows = sql.ErrNoRows

// touch executes a context-bound exec and returns the wrapped error.
func (db *DB) touch(ctx context.Context, query string, args ...any) error {
	_, err := db.sql.ExecContext(ctx, query, args...)
	return err
}
