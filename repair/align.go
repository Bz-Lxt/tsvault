package repair

import (
	"context"

	"github.com/Bz-Lxt/tsvault/wal"
)

// AlignJournal rewrites the journal so its records strictly match the store's
// applied state: it keeps records at or above the store's last applied
// sequence for each op and drops the rest. This is a destructive compaction
// used only when an operator has confirmed the store is the source of truth
// and the journal tail is stale.
type Aligner struct {
	journal *wal.Journal
}

func NewAligner(j *wal.Journal) *Aligner { return &Aligner{journal: j} }

// KeepFrom returns the sequence below which all journal records may be dropped
// given a set of per-op last-applied values.
func KeepFrom(applied map[string]uint64) uint64 {
	var min uint64
	first := true
	for _, seq := range applied {
		if first || seq < min {
			min = seq
			first = false
		}
	}
	return min
}

// TruncateToApplied truncates the journal prefix below the keep-from sequence.
func (a *Aligner) TruncateToApplied(applied map[string]uint64) error {
	keep := KeepFrom(applied)
	if keep == 0 {
		return nil
	}
	return a.journal.TruncatePrefix(keep)
}

// RecordCount returns the number of journaled records.
func (a *Aligner) RecordCount() (int, error) {
	recs, err := wal.ReplayFile(a.journal.Path())
	if err != nil {
		return 0, err
	}
	return len(recs), nil
}

// SafeToTruncate reports whether truncating below keepFrom would lose any
// unapplied record. It is the guard an operator should consult before calling
// TruncateToApplied.
func SafeToTruncate(ctx context.Context, db SeqReader, journalPath string, keepFrom uint64) (bool, error) {
	recs, err := wal.ReplayFile(journalPath)
	if err != nil {
		return false, err
	}
	for _, rec := range recs {
		if rec.Seq < keepFrom {
			applied, err := db.Seq(ctx, rec.Op)
			if err != nil {
				return false, err
			}
			if rec.Seq > applied {
				return false, nil
			}
		}
	}
	return true, nil
}

// SeqReader is the subset of *store.DB the aligner consults.
type SeqReader interface {
	Seq(ctx context.Context, op string) (uint64, error)
}
