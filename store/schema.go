package store

// schemaSQL creates the durable tables if they do not exist. The engine opens
// the same SQLite file on restart and relies on these tables surviving, plus
// the WAL replay, to restore committed state.
const schemaSQL = `
CREATE TABLE IF NOT EXISTS meta(
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS series(
	name TEXT PRIMARY KEY,
	unit TEXT NOT NULL DEFAULT 'count',
	retention_sec INTEGER NOT NULL DEFAULT 0,
	step_sec INTEGER NOT NULL DEFAULT 60,
	created TEXT NOT NULL DEFAULT '',
	updated TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS points(
	id TEXT PRIMARY KEY,
	series TEXT NOT NULL,
	ts INTEGER NOT NULL,
	value REAL NOT NULL,
	tag TEXT NOT NULL DEFAULT '',
	status TEXT NOT NULL DEFAULT 'written',
	seq INTEGER NOT NULL DEFAULT 0,
	created TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS points_series_ts ON points(series, ts);
CREATE INDEX IF NOT EXISTS points_series_status ON points(series, status);
CREATE TABLE IF NOT EXISTS blocks(
	id TEXT PRIMARY KEY,
	series TEXT NOT NULL,
	start_ts INTEGER NOT NULL,
	end_ts INTEGER NOT NULL,
	window INTEGER NOT NULL,
	count INTEGER NOT NULL,
	sum REAL NOT NULL,
	min REAL NOT NULL,
	max REAL NOT NULL,
	first REAL NOT NULL,
	last REAL NOT NULL,
	stamp TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS blocks_series_start ON blocks(series, start_ts);
CREATE TABLE IF NOT EXISTS journal_seq(
	op TEXT PRIMARY KEY,
	seq INTEGER NOT NULL
);
`

// Meta keys the engine writes.
const (
	MetaCheckpoint = "checkpoint"
	MetaOpened     = "opened"
	MetaLastSeq    = "last_seq"
)
