package quota

import "testing"

func TestCounter(t *testing.T) {
	c := New(2)
	if !c.Acquire() || !c.Acquire() {
		t.Fatal("acquire")
	}
	if c.Acquire() {
		t.Fatal("over limit")
	}
	if c.Used() != 2 || c.Free() != 0 {
		t.Fatalf("used/free: %d %d", c.Used(), c.Free())
	}
	c.Release()
	if c.Free() != 1 {
		t.Fatalf("after release free: %d", c.Free())
	}
}

func TestBucket(t *testing.T) {
	// capacity 2 -> two immediate allows when no time has elapsed.
	b := NewBucket(1, 2)
	if !b.Allow(0) || !b.Allow(0) {
		t.Fatal("initial allows")
	}
	if b.Allow(0) {
		t.Fatal("over capacity")
	}
	// Refill one second (1 token) at t=1e9ns, then allow at the same instant.
	b.Refill(1_000_000_000)
	if b.Tokens() < 1 {
		t.Fatalf("tokens after refill: %v", b.Tokens())
	}
	if !b.Allow(1_000_000_000) {
		t.Fatal("refill allow")
	}
}
