package codec

import (
	"encoding/binary"
	"encoding/json"
	"math"
)

// The codec package uses stdlib primitives through these local names so the
// varint file stays small and the math/binary imports live in one place.

const binaryMaxVarint = binary.MaxVarintLen64

func putUvarint(buf []byte, u uint64) int { return binary.PutUvarint(buf, u) }

func uvarint(buf []byte) (uint64, int) { return binary.Uvarint(buf) }

func mathFloat64Bits(v float64) uint64 { return math.Float64bits(v) }

func mathFloat64FromBits(b uint64) float64 { return math.Float64frombits(b) }

// marshalJSON renders a frame compactly for diagnostic dumps. It is not part
// of the wire format.
func marshalJSON(f Frame) ([]byte, error) {
	return json.Marshal(struct {
		Series string `json:"series"`
		Count  int    `json:"count"`
	}{f.Series, f.Count})
}

// SplitBody returns the body split at a delimiter byte.
func SplitBody(body []byte, delim byte) [][]byte {
	out := [][]byte{}
	start := 0
	for i, c := range body {
		if c == delim {
			out = append(out, body[start:i])
			start = i + 1
		}
	}
	out = append(out, body[start:])
	return out
}

// JoinBody is the inverse of SplitBody.
func JoinBody(parts [][]byte, delim byte) []byte {
	if len(parts) == 0 {
		return nil
	}
	total := 0
	for _, p := range parts {
		total += len(p) + 1
	}
	out := make([]byte, 0, total)
	for i, p := range parts {
		if i > 0 {
			out = append(out, delim)
		}
		out = append(out, p...)
	}
	return out
}

// EncodeSeq renders a 64-bit sequence as an 8-byte big-endian buffer.
func EncodeSeq(seq uint64) []byte {
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, seq)
	return buf
}

// DecodeSeq is the inverse of EncodeSeq.
func DecodeSeq(b []byte) uint64 {
	if len(b) < 8 {
		return 0
	}
	return binary.BigEndian.Uint64(b)
}
