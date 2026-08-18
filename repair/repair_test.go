package repair

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/Bz-Lxt/tsvault/clock"
	"github.com/Bz-Lxt/tsvault/store"
	"github.com/Bz-Lxt/tsvault/types"
	"github.com/Bz-Lxt/tsvault/wal"
)

func newDB(t *testing.T) *store.DB {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "series.sqlite"), clock.Beijing{})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestInspectNoGap(t *testing.T) {
	db := newDB(t)
	path := filepath.Join(filepath.Dir(db.Path()), "journal.wal")
	j, err := wal.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	if err := j.Append(wal.Record{Op: "write", Seq: 1, Body: []byte(`{}`)}); err != nil {
		t.Fatal(err)
	}
	_ = db.SetSeq(context.Background(), "write", 1)
	gaps, err := Inspect(context.Background(), db, path)
	if err != nil {
		t.Fatal(err)
	}
	if HasGap(gaps) {
		t.Fatalf("expected no gap: %+v", gaps)
	}
}

func TestInspectDetectsGap(t *testing.T) {
	db := newDB(t)
	path := filepath.Join(filepath.Dir(db.Path()), "journal.wal")
	j, err := wal.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	if err := j.Append(wal.Record{Op: "write", Seq: 1, Body: []byte(`{}`)}); err != nil {
		t.Fatal(err)
	}
	if err := j.Append(wal.Record{Op: "write", Seq: 2, Body: []byte(`{}`)}); err != nil {
		t.Fatal(err)
	}
	_ = db.SetSeq(context.Background(), "write", 1)
	gaps, err := Inspect(context.Background(), db, path)
	if err != nil {
		t.Fatal(err)
	}
	if !HasGap(gaps) {
		t.Fatalf("expected gap: %+v", gaps)
	}
}

func TestApplyMissing(t *testing.T) {
	db := newDB(t)
	path := filepath.Join(filepath.Dir(db.Path()), "journal.wal")
	j, err := wal.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	body, _ := wal.PayloadBytes(struct {
		Series string        `json:"series"`
		Points []types.Point `json:"points"`
	}{Series: "cpu", Points: []types.Point{{Ts: 1, Value: 1}}})
	if err := j.Append(wal.Record{Op: "write", Seq: 1, Body: body}); err != nil {
		t.Fatal(err)
	}
	n, err := ApplyMissing(context.Background(), db, path, func(ctx context.Context, rec wal.Record) error {
		return ApplyWriteRecord(db, rec)
	})
	if err != nil || n != 1 {
		t.Fatalf("apply: %d %v", n, err)
	}
	cnt, _ := db.CountPoints(context.Background(), "cpu")
	if cnt != 1 {
		t.Fatalf("count: %d", cnt)
	}
}

func TestReportAndTotal(t *testing.T) {
	gaps := []Gap{{Op: "write", Missing: 2}, {Op: "rollup", Missing: 3}}
	if TotalMissing(gaps) != 5 {
		t.Fatal("total")
	}
	if Report(gaps) == "" {
		t.Fatal("report")
	}
}

func TestVerify(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.wal")
	j, err := wal.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	if err := j.Append(wal.Record{Op: "write", Seq: 1, Body: []byte(`{}`)}); err != nil {
		t.Fatal(err)
	}
	if err := Verify(path); err != nil {
		t.Fatalf("verify: %v", err)
	}
}
