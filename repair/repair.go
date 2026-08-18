// Package repair diagnoses and reconciles drift between the WAL and the store.
// After a crash the journal may contain records the store never applied; the
// engine's replay path handles the common case. Repair is the operator-facing
// tool for deeper divergence: it reports the gap and re-applies the missing
// records, optionally verifying sequence monotonicity first.
package repair

import (
	"context"
	"fmt"

	"github.com/Bz-Lxt/tsvault/store"
	"github.com/Bz-Lxt/tsvault/wal"
)

// Gap describes the divergence between the WAL and the store's last applied
// sequence for an op.
type Gap struct {
	Op           string
	LastApplied  uint64
	LastJournaled uint64
	Missing      int
}

// Inspect computes the gap for each op present in the journal. A gap is
// non-zero when the journal's last sequence exceeds the store's last applied.
func Inspect(ctx context.Context, db *store.DB, journalPath string) ([]Gap, error) {
	recs, err := wal.ReplayFile(journalPath)
	if err != nil {
		return nil, err
	}
	byOp := wal.GroupByOp(recs)
	out := make([]Gap, 0, len(byOp))
	for op := range byOp {
		applied, err := db.Seq(ctx, op)
		if err != nil {
			return nil, err
		}
		last := wal.LastSeq(wal.FilterOp(recs, op))
		missing := 0
		if last > applied {
			missing = int(last - applied)
		}
		out = append(out, Gap{Op: op, LastApplied: applied, LastJournaled: last, Missing: missing})
	}
	return out, nil
}

// HasGap reports whether any op shows unapplied journal records.
func HasGap(gaps []Gap) bool {
	for _, g := range gaps {
		if g.Missing > 0 {
			return true
		}
	}
	return false
}

// Verify runs the WAL structural verifier and returns the first problem.
func Verify(journalPath string) error {
	recs, err := wal.ReplayFile(journalPath)
	if err != nil {
		return err
	}
	return wal.Verify(recs)
}

// Report renders a human-readable summary of the gaps.
func Report(gaps []Gap) string {
	if len(gaps) == 0 {
		return "no journal records"
	}
	out := ""
	for _, g := range gaps {
		if out != "" {
			out += "\n"
		}
		out += fmt.Sprintf("op=%s applied=%d journaled=%d missing=%d",
			g.Op, g.LastApplied, g.LastJournaled, g.Missing)
	}
	return out
}

// TotalMissing sums the missing counts across all ops.
func TotalMissing(gaps []Gap) int {
	var n int
	for _, g := range gaps {
		n += g.Missing
	}
	return n
}

// ApplyMissing re-applies the journaled records the store has not yet seen.
// The apply function is responsible for making each record idempotent; the
// store's content-addressed upserts already are.
func ApplyMissing(ctx context.Context, db *store.DB, journalPath string, apply func(context.Context, wal.Record) error) (int, error) {
	recs, err := wal.ReplayFile(journalPath)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, rec := range recs {
		applied, _ := db.Seq(ctx, rec.Op)
		if rec.Seq <= applied {
			continue
		}
		if err := apply(ctx, rec); err != nil {
			return n, err
		}
		if err := db.SetSeq(ctx, rec.Op, rec.Seq); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// ConsistencyReport bundles the journal inspection result for the ops page.
type ConsistencyReport struct {
	Gaps    []Gap
	Verify  error
	Records int
}

// InspectAll builds a full consistency report for the journal.
func InspectAll(ctx context.Context, db *store.DB, journalPath string) (ConsistencyReport, error) {
	rep := ConsistencyReport{}
	gaps, err := Inspect(ctx, db, journalPath)
	if err != nil {
		return rep, err
	}
	rep.Gaps = gaps
	rep.Verify = Verify(journalPath)
	recs, err := wal.ReplayFile(journalPath)
	if err != nil {
		return rep, err
	}
	rep.Records = len(recs)
	return rep, nil
}
