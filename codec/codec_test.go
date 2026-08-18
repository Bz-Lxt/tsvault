package codec

import (
	"testing"

	"github.com/Bz-Lxt/tsvault/types"
)

func TestEncodeDecodeRoundTrip(t *testing.T) {
	points := []types.Point{
		{Series: "cpu", Ts: 100, Value: 1.5},
		{Series: "cpu", Ts: 160, Value: 2.5},
		{Series: "cpu", Ts: 220, Value: 3.5},
	}
	f, err := EncodeBatch(points)
	if err != nil {
		t.Fatal(err)
	}
	if f.Count != 3 {
		t.Fatalf("count: %d", f.Count)
	}
	out, err := DecodeBatch("cpu", f.Payload, f.Count)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 3 {
		t.Fatalf("decode: %d", len(out))
	}
	for i, p := range out {
		if p.Ts != points[i].Ts || p.Value != points[i].Value {
			t.Fatalf("point %d: %+v", i, p)
		}
	}
}

func TestEmptyFrame(t *testing.T) {
	f := EmptyFrame("cpu")
	out, err := DecodeFrame(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 0 {
		t.Fatalf("empty decode: %d", len(out))
	}
}

func TestFrameSize(t *testing.T) {
	if FrameSize(0) != 0 {
		t.Fatal("frame size 0")
	}
	if FrameSize(10) <= 0 {
		t.Fatalf("frame size 10: %d", FrameSize(10))
	}
}
