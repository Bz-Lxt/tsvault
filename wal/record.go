package wal

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
)

// Magic marks each frame so a truncated or foreign file fails replay cleanly.
const Magic uint32 = 0x54525631 // "TRV1"

// Record is one journaled action. Seq is the monotonic commit number; Body is
// the JSON-encoded payload; Stamp is the Beijing wall-clock string.
type Record struct {
	Op    string          `json:"op"`
	Seq   uint64          `json:"seq"`
	Body  json.RawMessage `json:"body"`
	Stamp string          `json:"stamp"`
}

// Encode frames a record as [magic:4][len:4][payload]. The length prefix lets
// ReplayFile recover even when the tail is torn by a kill mid-write.
func Encode(rec Record) ([]byte, error) {
	payload, err := json.Marshal(rec)
	if err != nil {
		return nil, err
	}
	buf := make([]byte, 8+len(payload))
	binary.BigEndian.PutUint32(buf[0:4], Magic)
	binary.BigEndian.PutUint32(buf[4:8], uint32(len(payload)))
	copy(buf[8:], payload)
	return buf, nil
}

// Decode parses one frame, validating magic and length.
func Decode(frame []byte) (Record, error) {
	if len(frame) < 8 {
		return Record{}, fmt.Errorf("short frame: %d bytes", len(frame))
	}
	if binary.BigEndian.Uint32(frame[0:4]) != Magic {
		return Record{}, fmt.Errorf("bad magic")
	}
	n := binary.BigEndian.Uint32(frame[4:8])
	if int(n) != len(frame)-8 {
		return Record{}, fmt.Errorf("length mismatch: header=%d body=%d", n, len(frame)-8)
	}
	var rec Record
	if err := json.Unmarshal(frame[8:], &rec); err != nil {
		return Record{}, err
	}
	return rec, nil
}

// PayloadBytes returns the marshaled body of a record.
func PayloadBytes(v any) ([]byte, error) { return json.Marshal(v) }

// ParsePayload unmarshals the body into v.
func ParsePayload(rec Record, v any) error {
	if len(rec.Body) == 0 {
		return nil
	}
	return json.Unmarshal(rec.Body, v)
}
