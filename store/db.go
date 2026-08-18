package store

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"

	"github.com/Bz-Lxt/tsvault/clock"

	_ "modernc.org/sqlite"
)

// DB wraps a single SQLite connection and the injectable clock. The connection
// pool is capped at one writer so SQLite serializes mutations and the engine
// can replay without lock surprises.
type DB struct {
	sql   *sql.DB
	clock clock.Clock
	path  string
}

// Open creates or opens the SQLite file, applies the schema, and returns a DB.
// clk defaults to the Beijing clock when nil.
func Open(path string, clk clock.Clock) (*DB, error) {
	if clk == nil {
		clk = clock.Beijing{}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	sqlDB, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	if _, err := sqlDB.Exec(`PRAGMA journal_mode=WAL;`); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	if _, err := sqlDB.Exec(`PRAGMA synchronous=NORMAL;`); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	if _, err := sqlDB.Exec(schemaSQL); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return &DB{sql: sqlDB, clock: clk, path: path}, nil
}

// Close releases the underlying connection.
func (db *DB) Close() error {
	if db == nil || db.sql == nil {
		return nil
	}
	return db.sql.Close()
}

// SQL exposes the connection for higher layers that need transactions.
func (db *DB) SQL() *sql.DB { return db.sql }

// Clock returns the configured clock.
func (db *DB) Clock() clock.Clock { return db.clock }

// Path returns the SQLite file path.
func (db *DB) Path() string { return db.path }

// SetMeta upserts a key/value into the meta table.
func (db *DB) SetMeta(ctx context.Context, key, value string) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO meta(key,value) VALUES(?,?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

// Meta reads a meta value, returning "" when absent.
func (db *DB) Meta(ctx context.Context, key string) (string, error) {
	var v string
	err := db.sql.QueryRowContext(ctx, `SELECT value FROM meta WHERE key=?`, key).Scan(&v)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return v, err
}

// SetSeq records the last committed sequence for an op.
func (db *DB) SetSeq(ctx context.Context, op string, seq uint64) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO journal_seq(op,seq) VALUES(?,?)
		ON CONFLICT(op) DO UPDATE SET seq=excluded.seq`, op, seq)
	return err
}

// Seq returns the last recorded sequence for an op, or 0.
func (db *DB) Seq(ctx context.Context, op string) (uint64, error) {
	var n int64
	err := db.sql.QueryRowContext(ctx, `SELECT seq FROM journal_seq WHERE op=?`, op).Scan(&n)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return uint64(n), err
}
