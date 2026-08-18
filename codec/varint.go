package codec

import "github.com/Bz-Lxt/tsvault/types"

// typesPoint is the local alias for types.Point so the codec stays decoupled
// from any future Point shape changes; a single edit point.
type typesPoint = types.Point

// state tracks the delta-of-delta timestamp encoder/decoder across a stream.
type state struct {
	prevTS    int64
	prevDelta int64
	started   bool
}

func newState() state { return state{} }

// AppendPoint encodes one point into the frame, updating the timestamp state
// in the frame's embedded header. The first call writes the absolute ts; later
// calls write the delta-of-delta (small for regular sampling).
func AppendPoint(f *Frame, p typesPoint) {
	if f.state == (state{}) {
		f.state = newState()
	}
	f.Payload = appendTS(f.Payload, &f.state, p.Ts)
	f.Payload = appendValue(f.Payload, p.Value)
	f.Count++
}

func appendTS(buf []byte, st *state, ts int64) []byte {
	if !st.started {
		// First sample: write the absolute ts as a zig-zag varint.
		buf = append(buf, encodeZigZag(ts)...)
		st.prevTS = ts
		st.prevDelta = 0
		st.started = true
		return buf
	}
	delta := ts - st.prevTS
	dod := delta - st.prevDelta
	st.prevTS = ts
	st.prevDelta = delta
	return append(buf, encodeZigZag(dod)...)
}

func appendValue(buf []byte, v float64) []byte {
	return append(buf, encodeZigZag(int64(mathFloat64Bits(v)))...)
}

func readTS(buf []byte, st *state) (int64, int, error) {
	if !st.started {
		ts, n, err := readZigZag(buf)
		if err != nil {
			return 0, 0, err
		}
		st.prevTS = ts
		st.started = true
		return ts, n, nil
	}
	dod, n, err := readZigZag(buf)
	if err != nil {
		return 0, 0, err
	}
	delta := st.prevDelta + dod
	ts := st.prevTS + delta
	st.prevTS = ts
	st.prevDelta = delta
	return ts, n, nil
}

func readValue(buf []byte) (float64, int, error) {
	val, n, err := readZigZag(buf)
	if err != nil {
		return 0, 0, err
	}
	return mathFloat64FromBits(uint64(val)), n, nil
}

// encodeZigZag maps a signed int to an unsigned varint input.
func encodeZigZag(n int64) []byte {
	u := uint64((n << 1) ^ (n >> 63))
	var buf [binaryMaxVarint]byte
	m := putUvarint(buf[:], u)
	return buf[:m]
}

func readZigZag(buf []byte) (int64, int, error) {
	u, n := uvarint(buf)
	if n <= 0 {
		return 0, 0, errShort
	}
	return int64(u>>1) ^ -int64(u&1), n, nil
}

var errShort = errString("codec: short payload")

type errString string

func (e errString) Error() string { return string(e) }
