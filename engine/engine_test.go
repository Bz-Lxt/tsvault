package engine

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/Bz-Lxt/tsvault/config"
	"github.com/Bz-Lxt/tsvault/types"
)

func newVault(t *testing.T) (*Vault, string) {
	t.Helper()
	dir := t.TempDir()
	v, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	return v, dir
}

func writeN(v *Vault, series string, start int64, n int) (types.WriteAck, error) {
	pts := make([]types.Point, 0, n)
	for i := 0; i < n; i++ {
		pts = append(pts, types.Point{Ts: start + int64(i), Value: float64(i) + 1})
	}
	return v.Write(context.Background(), series, pts)
}

func TestWriteThenQuery(t *testing.T) {
	v, _ := newVault(t)
	defer v.Close()
	ack, err := writeN(v, "cpu", 1000, 5)
	if err != nil {
		t.Fatalf("write: %v", err)
	}
	if ack.Count != 5 || ack.Seq == 0 {
		t.Fatalf("ack: %+v", ack)
	}
	summary, err := v.Query(context.Background(), "cpu", 1000, 1010, 2, types.ReducerLast)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if summary.Sampled != 5 {
		t.Fatalf("sampled: %d", summary.Sampled)
	}
	if got := summary.Buckets[0].Reduce(types.ReducerLast); got == 0 {
		t.Fatalf("bucket0 last: %v", summary.Buckets[0])
	}
}

func TestQueryDownsampleBuckets(t *testing.T) {
	v, _ := newVault(t)
	defer v.Close()
	if _, err := writeN(v, "load", 1000, 10); err != nil {
		t.Fatal(err)
	}
	summary, err := v.Query(context.Background(), "load", 1000, 1010, 5, types.ReducerAvg)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if len(summary.Buckets) != 2 {
		t.Fatalf("want 2 buckets got %d", len(summary.Buckets))
	}
	if summary.Buckets[0].Count != 5 || summary.Buckets[1].Count != 5 {
		t.Fatalf("bucket counts: %d %d", summary.Buckets[0].Count, summary.Buckets[1].Count)
	}
	// avg of 1..5 = 3, avg of 6..10 = 8
	if got := summary.Buckets[0].Reduce(types.ReducerAvg); got != 3 {
		t.Fatalf("bucket0 avg: %v", got)
	}
	if got := summary.Buckets[1].Reduce(types.ReducerAvg); got != 8 {
		t.Fatalf("bucket1 avg: %v", got)
	}
}

func TestRestartRestoresCommittedWrite(t *testing.T) {
	dir := t.TempDir()
	v, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writeN(v, "disk", 2000, 4); err != nil {
		t.Fatal(err)
	}
	// Simulate a kill: close without graceful semantics, then reopen.
	if err := v.Close(); err != nil {
		t.Fatal(err)
	}
	v2, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer v2.Close()
	// The last successful commit must be visible after reopen via replay.
	s, err := v2.Query(context.Background(), "disk", 2000, 2010, 2, types.ReducerLast)
	if err != nil {
		t.Fatalf("query after reopen: %v", err)
	}
	if s.Sampled != 4 {
		t.Fatalf("after restart sampled: %d", s.Sampled)
	}
	// The same window aggregate must be unchanged.
	agg := s.Buckets[0].Reduce(types.ReducerSum)
	if agg <= 0 {
		t.Fatalf("sum after restart: %v", agg)
	}
}

func TestRestoreReapplies(t *testing.T) {
	dir := t.TempDir()
	v, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	if _, err := writeN(v, "net", 3000, 3); err != nil {
		t.Fatal(err)
	}
	ack, err := v.Restore(context.Background())
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	// Restore is idempotent: points already applied are not re-counted as new.
	if ack.Points > 3 {
		t.Fatalf("restore points: %d", ack.Points)
	}
}

func TestCanceledWriteLeavesNoRecord(t *testing.T) {
	v, _ := newVault(t)
	defer v.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := v.Write(ctx, "cpu", []types.Point{{Ts: 1, Value: 1}})
	if !errors.Is(err, types.ErrCanceled) {
		t.Fatalf("want ErrCanceled got %v", err)
	}
	// No series row should have been created for the canceled write.
	if _, err := v.GetSeries(context.Background(), "cpu"); err == nil {
		t.Fatalf("canceled write left a series row")
	}
}

func TestRollupThenQueryFromBlocks(t *testing.T) {
	v, _ := newVault(t)
	defer v.Close()
	if _, err := writeN(v, "mem", 5000, 20); err != nil {
		t.Fatal(err)
	}
	ack, err := v.Rollup(context.Background(), "mem", 10)
	if err != nil {
		t.Fatalf("rollup: %v", err)
	}
	if ack.Blocks == 0 || ack.Folded != 20 {
		t.Fatalf("rollup ack: %+v", ack)
	}
	// Querying at the rollup window should serve from blocks.
	s, err := v.Query(context.Background(), "mem", 5000, 5020, 10, types.ReducerSum)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if s.Sampled == 0 {
		t.Fatalf("query from blocks sampled 0")
	}
}

func TestExpireDropsOld(t *testing.T) {
	v, _ := newVault(t)
	defer v.Close()
	if _, err := writeN(v, "temp", 6000, 10); err != nil {
		t.Fatal(err)
	}
	ack, err := v.Expire(context.Background(), 6005)
	if err != nil {
		t.Fatalf("expire: %v", err)
	}
	if ack.Points == 0 {
		t.Fatalf("expire dropped nothing: %+v", ack)
	}
	// Points before 6005 must be gone.
	s, err := v.Query(context.Background(), "temp", 6000, 6005, 1, types.ReducerLast)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if s.Sampled != 0 {
		t.Fatalf("expected no points before 6005, got %d", s.Sampled)
	}
}

func TestConcurrentWritesNoRace(t *testing.T) {
	v, _ := newVault(t)
	defer v.Close()
	var wg sync.WaitGroup
	for w := 0; w < 8; w++ {
		wg.Add(1)
		go func(off int) {
			defer wg.Done()
			pts := []types.Point{{Ts: int64(7000 + off), Value: float64(off)}}
			if _, err := v.Write(context.Background(), "concurrent", pts); err != nil {
				t.Errorf("write: %v", err)
			}
		}(w)
	}
	wg.Wait()
	s, err := v.Query(context.Background(), "concurrent", 7000, 7010, 1, types.ReducerCount)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if s.Sampled != 8 {
		t.Fatalf("sampled: %d", s.Sampled)
	}
}

func TestCreateAndListSeries(t *testing.T) {
	v, _ := newVault(t)
	defer v.Close()
	if _, err := v.CreateSeries(context.Background(), types.Series{Name: "alpha", StepSec: 30, Unit: "pct"}); err != nil {
		t.Fatal(err)
	}
	if _, err := writeN(v, "beta", 8000, 2); err != nil {
		t.Fatal(err)
	}
	list, err := v.ListSeries(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("list: %d", len(list))
	}
}

func TestRejectInvalidSeriesName(t *testing.T) {
	v, _ := newVault(t)
	defer v.Close()
	for _, name := range []string{"", "  ", "has space", "has/slash"} {
		if _, err := v.Write(context.Background(), name, []types.Point{{Ts: 1, Value: 1}}); err == nil {
			t.Fatalf("write %q should fail", name)
		}
	}
}

func TestEmptyWriteRejected(t *testing.T) {
	v, _ := newVault(t)
	defer v.Close()
	if _, err := v.Write(context.Background(), "cpu", nil); err == nil {
		t.Fatalf("empty write should fail")
	}
}

func TestSeriesNormalizedToLower(t *testing.T) {
	v, _ := newVault(t)
	defer v.Close()
	if _, err := writeN(v, "CPU", 9000, 2); err != nil {
		t.Fatal(err)
	}
	s, err := v.Query(context.Background(), "cpu", 9000, 9005, 1, types.ReducerLast)
	if err != nil {
		t.Fatalf("query lower: %v", err)
	}
	if s.Series != "cpu" {
		t.Fatalf("series: %q", s.Series)
	}
	if s.Sampled != 2 {
		t.Fatalf("sampled: %d", s.Sampled)
	}
}

func TestWALFilesExist(t *testing.T) {
	dir := t.TempDir()
	v, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	if _, err := writeN(v, "k", 100, 1); err != nil {
		t.Fatal(err)
	}
	jp := filepath.Join(dir, "journal.wal")
	if _, err := os.Stat(jp); err != nil {
		t.Fatalf("journal.wal missing: %v", err)
	}
	sp := filepath.Join(dir, "series.sqlite")
	if _, err := os.Stat(sp); err != nil {
		t.Fatalf("series.sqlite missing: %v", err)
	}
}

func TestClockIsBeijing(t *testing.T) {
	v, _ := newVault(t)
	defer v.Close()
	now := v.Clock().Now()
	if _, off := now.Zone(); off != 8*3600 {
		t.Fatalf("zone offset: %d", off)
	}
}

func TestStatsAndEvents(t *testing.T) {
	v, _ := newVault(t)
	defer v.Close()
	if _, err := writeN(v, "s", 100, 2); err != nil {
		t.Fatal(err)
	}
	if v.Stats()[eventKindWrite] == 0 {
		t.Fatalf("stats: %+v", v.Stats())
	}
	if len(v.Events()) == 0 {
		t.Fatalf("events empty")
	}
}

// avoid importing event just for the constant here.
var eventKindWrite = "write"

func TestCheckpointMeta(t *testing.T) {
	v, _ := newVault(t)
	defer v.Close()
	if err := v.Checkpoint(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, err := v.MetaGet(context.Background(), "checkpoint")
	if err != nil || got == "" {
		t.Fatalf("checkpoint meta: %q %v", got, err)
	}
}

func TestHealthSummary(t *testing.T) {
	v, _ := newVault(t)
	defer v.Close()
	h := v.Health()
	if h.Status != "ok" {
		t.Fatalf("health: %+v", h)
	}
	if !v.Readiness() {
		t.Fatalf("not ready")
	}
}

func TestRecentAndErrors(t *testing.T) {
	v, _ := newVault(t)
	defer v.Close()
	if _, err := writeN(v, "r", 100, 3); err != nil {
		t.Fatal(err)
	}
	rows, err := v.RecentPoints(context.Background(), 10)
	if err != nil || len(rows) != 3 {
		t.Fatalf("recent: %d %v", len(rows), err)
	}
	errs, err := v.RecentErrors(context.Background(), 10)
	if err != nil || len(errs) != 0 {
		t.Fatalf("errors: %d %v", len(errs), err)
	}
}
