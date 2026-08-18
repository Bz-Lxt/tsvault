package digest

import "testing"

func TestSumBytesAndString(t *testing.T) {
	if SumBytes(nil) == "" {
		t.Fatal("sum bytes")
	}
	if SumString("x") == "" {
		t.Fatal("sum string")
	}
	if Short("x", 8) != SumString("x")[:8] {
		t.Fatal("short")
	}
}

func TestChain(t *testing.T) {
	c := NewChain()
	c.AddString("a").AddString("b").AddUint64(1)
	s1 := c.Sum()
	c2 := NewChain()
	c2.AddString("a").AddString("b").AddUint64(1)
	if c2.Sum() != s1 {
		t.Fatal("chain not deterministic")
	}
}

func TestFold(t *testing.T) {
	if Fold(SumString("x")) == 0 {
		t.Fatal("fold")
	}
	if Fold("short") != 0 {
		t.Fatal("fold short")
	}
	if FoldString("x") == 0 {
		t.Fatal("fold string")
	}
	if XorPair(5, 3) != 6 {
		t.Fatal("xor")
	}
}

func TestSumUint64(t *testing.T) {
	if len(SumUint64(42)) != 32 {
		t.Fatalf("sum uint64 len: %d", len(SumUint64(42)))
	}
}
