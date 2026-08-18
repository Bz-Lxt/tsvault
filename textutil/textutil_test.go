package textutil

import "testing"

func TestClipNonEmpty(t *testing.T) {
	if Clip("  ab  ", 4) != "ab" {
		t.Fatal("clip")
	}
	if Clip("abcdef", 3) != "abc" {
		t.Fatal("clip len")
	}
	if !NonEmpty(" x ") || NonEmpty("   ") {
		t.Fatal("nonempty")
	}
}

func TestCSV(t *testing.T) {
	parts := SplitCSV("a, b ,c,")
	if len(parts) != 3 || parts[1] != "b" {
		t.Fatalf("split: %v", parts)
	}
	if JoinCSV([]string{"a", " ", "b"}) != "a,b" {
		t.Fatal("join")
	}
}

func TestChunkConcat(t *testing.T) {
	parts := Chunk([]byte("abcdef"), 2)
	if len(parts) != 3 || string(parts[1]) != "cd" {
		t.Fatalf("chunk: %v", parts)
	}
	if string(Concat(parts)) != "abcdef" {
		t.Fatal("concat")
	}
}

func TestPad(t *testing.T) {
	if Pad("5", '0', 3) != "005" {
		t.Fatalf("pad: %q", Pad("5", '0', 3))
	}
}

func TestSnakeLower(t *testing.T) {
	if Snake("CPU Usage") != "cpu_usage" {
		t.Fatalf("snake: %q", Snake("CPU Usage"))
	}
	if Lower("  X  ") != "x" {
		t.Fatal("lower")
	}
}

func TestQuoteUnquote(t *testing.T) {
	s := Quote(`a"b\c`)
	if Unquote(s) != `a"b\c` {
		t.Fatalf("quote: %q -> %q -> %q", `a"b\c`, s, Unquote(s))
	}
}

func TestTruncLines(t *testing.T) {
	if Trunc("abcdef", 3) != "abc..." {
		t.Fatal("trunc")
	}
	lines := Lines("a\nb\nc")
	if len(lines) != 3 {
		t.Fatalf("lines: %d", len(lines))
	}
}
