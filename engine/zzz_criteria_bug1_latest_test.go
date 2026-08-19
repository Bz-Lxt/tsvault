package engine_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/Bz-Lxt/tsvault/config"
	"github.com/Bz-Lxt/tsvault/engine"
	"github.com/Bz-Lxt/tsvault/types"
)

// closeOrAbort closes the vault but never blocks the test: on a path where the
// engine lock is held by a stuck reader, Close must not pin the whole test run.
func closeOrAbort(t *testing.T, v *engine.Vault) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		_ = v.Close()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(300 * time.Millisecond):
	}
}

// TestLatestAfterWrite asks the engine for the most recently committed point
// of a series right after writing one. The call must return promptly with the
// committed value; a permanent hang is a defect.
func TestLatestAfterWrite(t *testing.T) {
	v, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0"})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer closeOrAbort(t, v)

	pts := []types.Point{{Ts: 1700000000, Value: 1.5}}
	if _, err := v.Write(context.Background(), "cpu", pts); err != nil {
		t.Fatalf("write: %v", err)
	}

	done := make(chan struct{})
	var got types.Point
	go func() {
		got, _ = v.Latest(context.Background(), "cpu")
		close(done)
	}()
	select {
	case <-done:
		if got.Value != 1.5 || got.Ts != 1700000000 || got.Series != "cpu" {
			t.Fatalf("latest point: %+v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("Latest did not return within 1s")
	}
}

// TestLatestAfterWriteConcurrentWriters drives several writers at once and
// then reads the latest point. The read must still return promptly with one
// of the committed values; a permanent hang is a defect.
func TestLatestAfterWriteConcurrentWriters(t *testing.T) {
	v, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0"})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer closeOrAbort(t, v)

	const writers = 8
	start := make(chan struct{})
	var wg sync.WaitGroup
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, _ = v.Write(context.Background(), "load",
				[]types.Point{{Ts: int64(2000 + i), Value: float64(i)}})
		}(w)
	}
	close(start)
	wg.Wait()

	done := make(chan struct{})
	var got types.Point
	go func() {
		got, _ = v.Latest(context.Background(), "load")
		close(done)
	}()
	select {
	case <-done:
		if got.Series != "load" || got.Value < 0 || got.Ts < 2000 {
			t.Fatalf("latest point: %+v", got)
		}
	case <-time.After(time.Second):
		t.Fatal("Latest did not return within 1s")
	}
}
