package store

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/Bz-Lxt/tsvault/clock"
	"github.com/Bz-Lxt/tsvault/idgen"
	"github.com/Bz-Lxt/tsvault/types"
)

func newDB(t *testing.T) *DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "series.sqlite"), clock.Beijing{})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestPutAndGetPoint(t *testing.T) {
	db := newDB(t)
	ctx := context.Background()
	if err := db.PutPoint(ctx, types.Point{Series: "cpu", Ts: 1, Value: 2.5}, 1, "now"); err != nil {
		t.Fatal(err)
	}
	id := idgen.ForPoint("cpu", 1, 2.5)
	p, status, err := db.GetPoint(ctx, id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if p.Value != 2.5 || status != types.StatusWritten {
		t.Fatalf("point: %+v %s", p, status)
	}
}

func TestPutPointsAndQueryRange(t *testing.T) {
	db := newDB(t)
	ctx := context.Background()
	pts := []types.Point{{Ts: 1, Value: 1}, {Ts: 2, Value: 2}, {Ts: 3, Value: 3}, {Ts: 4, Value: 4}}
	n, err := db.PutPoints(ctx, "load", pts, 1, "now")
	if err != nil || n != 4 {
		t.Fatalf("putpoints: %d %v", n, err)
	}
	got, err := db.PointsInRange(ctx, "load", 2, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("range: %d", len(got))
	}
	count, _ := db.CountPoints(ctx, "load")
	if count != 4 {
		t.Fatalf("count: %d", count)
	}
}

func TestBlocksRoundTrip(t *testing.T) {
	db := newDB(t)
	ctx := context.Background()
	blocks := []types.RollupBlock{
		{Series: "mem", Start: 0, End: 10, Window: 10, Count: 3, Sum: 6, Min: 1, Max: 3, First: 1, Last: 3},
		{Series: "mem", Start: 10, End: 20, Window: 10, Count: 2, Sum: 5, Min: 2, Max: 3, First: 2, Last: 3},
	}
	n, err := db.PutBlocks(ctx, blocks)
	if err != nil || n != 2 {
		t.Fatalf("putblocks: %d %v", n, err)
	}
	got, err := db.BlocksInRange(ctx, "mem", 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("blocks: %d", len(got))
	}
}

func TestExpirePoints(t *testing.T) {
	db := newDB(t)
	ctx := context.Background()
	pts := []types.Point{{Ts: 1, Value: 1}, {Ts: 5, Value: 5}, {Ts: 10, Value: 10}}
	_, _ = db.PutPoints(ctx, "e", pts, 1, "now")
	n, err := db.DeletePointsBefore(ctx, "e", 5)
	if err != nil || n != 1 {
		t.Fatalf("delete: %d %v", n, err)
	}
	count, _ := db.CountPoints(ctx, "e")
	if count != 2 {
		t.Fatalf("after delete count: %d", count)
	}
}

func TestSeriesCRUD(t *testing.T) {
	db := newDB(t)
	ctx := context.Background()
	s := types.Series{Name: "net", Unit: "kbps", StepSec: 30}
	if err := db.PutSeries(ctx, s); err != nil {
		t.Fatal(err)
	}
	got, err := db.GetSeries(ctx, "net")
	if err != nil {
		t.Fatal(err)
	}
	if got.Unit != "kbps" || got.StepSec != 30 {
		t.Fatalf("got: %+v", got)
	}
	list, _ := db.ListSeries(ctx)
	if len(list) != 1 {
		t.Fatalf("list: %d", len(list))
	}
}

func TestMetaAndSeq(t *testing.T) {
	db := newDB(t)
	ctx := context.Background()
	if err := db.SetMeta(ctx, "k", "v1"); err != nil {
		t.Fatal(err)
	}
	v, _ := db.Meta(ctx, "k")
	if v != "v1" {
		t.Fatalf("meta: %q", v)
	}
	if err := db.SetSeq(ctx, "write", 42); err != nil {
		t.Fatal(err)
	}
	seq, _ := db.Seq(ctx, "write")
	if seq != 42 {
		t.Fatalf("seq: %d", seq)
	}
}

func TestRecentAndAggregates(t *testing.T) {
	db := newDB(t)
	ctx := context.Background()
	pts := []types.Point{{Ts: 1, Value: 1}, {Ts: 2, Value: 2}, {Ts: 3, Value: 3}}
	_, _ = db.PutPoints(ctx, "r", pts, 1, "now")
	rows, err := db.RecentPoints(ctx, 10)
	if err != nil || len(rows) != 3 {
		t.Fatalf("recent: %d %v", len(rows), err)
	}
	sum, _ := db.SumValue(ctx, "r", 1, 4)
	if sum != 6 {
		t.Fatalf("sum: %v", sum)
	}
	avg, _ := db.AvgValue(ctx, "r", 1, 4)
	if avg != 2 {
		t.Fatalf("avg: %v", avg)
	}
	minTS, maxTS, _ := db.MinMaxTS(ctx, "r")
	if minTS != 1 || maxTS != 3 {
		t.Fatalf("minmax: %d %d", minTS, maxTS)
	}
}

func TestTableCounts(t *testing.T) {
	db := newDB(t)
	ctx := context.Background()
	_, _ = db.PutPoints(ctx, "t", []types.Point{{Ts: 1, Value: 1}}, 1, "now")
	counts, err := db.TableCounts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if counts["points"] != 1 {
		t.Fatalf("counts: %+v", counts)
	}
}

func TestIntegrityCheck(t *testing.T) {
	db := newDB(t)
	lines, err := db.IntegrityCheck(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) == 0 || lines[0] != "ok" {
		t.Fatalf("integrity: %v", lines)
	}
}
