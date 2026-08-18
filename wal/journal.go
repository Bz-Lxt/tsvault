package wal

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Journal is an append-only, fsync-on-append file of framed Records. It is the
// durability layer: every successful Write is durably appended before the
// store is mutated, so a kill between append and store-mutation is recovered
// by replay.
type Journal struct {
	mu   sync.Mutex
	path string
	file *os.File
	seq  uint64
}

// Open creates or opens the journal file and replays it to recover the last
// committed sequence number. The file handle stays open for appends.
func Open(path string) (*Journal, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	j := &Journal{path: path, file: f}
	recs, err := ReplayFile(path)
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	if n := len(recs); n > 0 {
		j.seq = recs[n-1].Seq
	}
	if _, err := f.Seek(0, 2); err != nil {
		_ = f.Close()
		return nil, err
	}
	return j, nil
}

// Path returns the journal file path.
func (j *Journal) Path() string { return j.path }

// Seq returns the last committed sequence number.
func (j *Journal) Seq() uint64 {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.seq
}

// NextSeq returns the next monotonic sequence number without appending.
func (j *Journal) NextSeq() uint64 {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.seq++
	return j.seq
}

// Append writes a framed record and fsyncs. If rec.Seq is zero, the journal
// assigns the next sequence; otherwise it adopts the caller's sequence and
// advances the high-water mark.
func (j *Journal) Append(rec Record) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if rec.Seq == 0 {
		j.seq++
		rec.Seq = j.seq
	} else if rec.Seq > j.seq {
		j.seq = rec.Seq
	}
	frame, err := Encode(rec)
	if err != nil {
		return err
	}
	if _, err := j.file.Write(frame); err != nil {
		return err
	}
	return j.file.Sync()
}

// Close flushes and closes the underlying file.
func (j *Journal) Close() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.file == nil {
		return nil
	}
	err := j.file.Close()
	j.file = nil
	return err
}

// TruncatePrefix rewrites the journal keeping only records with Seq >= keepFrom.
// It is called by Expire so the journal does not grow without bound.
func (j *Journal) TruncatePrefix(keepFrom uint64) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	recs, err := ReplayFile(j.path)
	if err != nil {
		return err
	}
	keep := make([]Record, 0, len(recs))
	for _, rec := range recs {
		if rec.Seq >= keepFrom {
			keep = append(keep, rec)
		}
	}
	tmp := j.path + ".tmp"
	tf, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	for _, rec := range keep {
		frame, err := Encode(rec)
		if err != nil {
			_ = tf.Close()
			return err
		}
		if _, err := tf.Write(frame); err != nil {
			_ = tf.Close()
			return err
		}
	}
	if err := tf.Sync(); err != nil {
		_ = tf.Close()
		return err
	}
	if err := tf.Close(); err != nil {
		return err
	}
	if j.file != nil {
		if err := j.file.Close(); err != nil {
			return err
		}
	}
	if err := os.Rename(tmp, j.path); err != nil {
		return err
	}
	f, err := os.OpenFile(j.path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Seek(0, 2); err != nil {
		_ = f.Close()
		return err
	}
	j.file = f
	return nil
}

// ReplayFile reads and decodes every complete frame in path. A torn tail
// (partial frame from a kill mid-write) is silently dropped because the
// length prefix will not line up; the records before it are returned intact.
func ReplayFile(path string) ([]Record, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Record
	i := 0
	for i+8 <= len(raw) {
		n := int(uint32(raw[i+4])<<24 | uint32(raw[i+5])<<16 | uint32(raw[i+6])<<8 | uint32(raw[i+7]))
		end := i + 8 + n
		if n < 0 || end > len(raw) {
			break
		}
		rec, err := Decode(raw[i:end])
		if err != nil {
			return nil, fmt.Errorf("replay offset %d: %w", i, err)
		}
		out = append(out, rec)
		i = end
	}
	return out, nil
}
