package engine_test

import (
	"context"
	"testing"

	"github.com/Bz-Lxt/tsvault/config"
	"github.com/Bz-Lxt/tsvault/engine"
	"github.com/Bz-Lxt/tsvault/types"
)

// TestQueryStartsBeforeFirstBlockReturnsSummary asserts that a range query
// whose start lands ahead of the series' earliest rollup block returns a
// summary instead of crashing. After a rollup the first block begins at the
// oldest window boundary; asking for a window that starts before that boundary
// must still produce a result, since a client cannot know the exact block
// alignment ahead of time.
func TestQueryStartsBeforeFirstBlockReturnsSummary(t *testing.T) {
	v, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0"})
	if err != nil {
		t.Fatalf("open vault: %v", err)
	}
	defer v.Close()

	pts := make([]types.Point, 0, 20)
	for i := 0; i < 20; i++ {
		pts = append(pts, types.Point{Ts: int64(5000 + i), Value: float64(i + 1)})
	}
	if _, err := v.Write(context.Background(), "mem", pts); err != nil {
		t.Fatalf("write points: %v", err)
	}
	if _, err := v.Rollup(context.Background(), "mem", 10); err != nil {
		t.Fatalf("rollup: %v", err)
	}

	// The first rollup block starts at 5000; query from 4900 so the request
	// window begins before any block exists. The block-served path must return
	// a summary rather than dereferencing a missing leading block.
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Query panicked when the window starts before the first block: %v", r)
		}
	}()
	summary, err := v.Query(context.Background(), "mem", 4900, 5020, 10, types.ReducerSum)
	if err != nil {
		t.Fatalf("query returned error: %v", err)
	}
	if summary.Series != "mem" {
		t.Fatalf("summary series = %q, want mem", summary.Series)
	}
}
