package config

import "path/filepath"

func SQLitePath(dir string) string { return filepath.Join(dir, "series.sqlite") }

func WALPath(dir string) string { return filepath.Join(dir, "journal.wal") }

func SegmentsDir(dir string) string { return filepath.Join(dir, "segments") }

func DataDir(dir string) string { return filepath.Clean(dir) }
