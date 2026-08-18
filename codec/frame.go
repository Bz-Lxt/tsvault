package codec

import "github.com/Bz-Lxt/tsvault/types"

// Frame is one encoded sample group. Payload holds the compressed bytes and
// Count lets a reader pre-size the decode buffer without scanning. State is
// the streaming timestamp encoder carried alongside the payload.
type Frame struct {
	Series  string
	Count   int
	Payload []byte
	state   state
}

// EncodePoint packs a single point into the frame's payload, appending.
func EncodePoint(f *Frame, p types.Point) {
	AppendPoint(f, p)
}

// DecodeFrame reads count samples back out of a frame.
func DecodeFrame(f Frame) ([]types.Point, error) {
	out := make([]types.Point, 0, f.Count)
	st := newState()
	i := 0
	payload := f.Payload
	for i < len(payload) && len(out) < f.Count {
		ts, n, err := readTS(payload[i:], &st)
		if err != nil {
			return nil, err
		}
		i += n
		val, n2, err := readValue(payload[i:])
		if err != nil {
			return nil, err
		}
		i += n2
		out = append(out, types.Point{Series: f.Series, Ts: ts, Value: val})
	}
	return out, nil
}

// FrameBytes returns the payload of an encoded frame.
func FrameBytes(f Frame) []byte { return f.Payload }

// FrameCount returns the sample count recorded in the frame.
func FrameCount(f Frame) int { return f.Count }

// EmptyFrame builds a fresh frame for a series.
func EmptyFrame(series string) Frame { return Frame{Series: series} }

// EncodeBatch encodes a slice of points into one frame payload.
func EncodeBatch(points []types.Point) (Frame, error) {
	f := Frame{Series: seriesOf(points)}
	for _, p := range points {
		if f.Series == "" {
			f.Series = p.Series
		}
		EncodePoint(&f, p)
	}
	return f, nil
}

// DecodeBatch is the inverse of EncodeBatch.
func DecodeBatch(series string, payload []byte, count int) ([]types.Point, error) {
	return DecodeFrame(Frame{Series: series, Payload: payload, Count: count})
}

// FrameSize estimates the encoded byte length of n points.
func FrameSize(n int) int {
	if n <= 0 {
		return 0
	}
	return n * 4
}

func seriesOf(points []types.Point) string {
	for _, p := range points {
		if p.Series != "" {
			return p.Series
		}
	}
	return ""
}
