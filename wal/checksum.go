package wal

import (
	"crypto/sha256"
	"encoding/binary"
)

// Checksum returns a 32-bit CRC-style checksum over a sequence of records by
// folding each frame's bytes. It is the integrity guard the verify path uses
// to detect a silently truncated or rewritten journal.
func Checksum(recs []Record) uint32 {
	var sum uint32
	for _, rec := range recs {
		frame, err := Encode(rec)
		if err != nil {
			continue
		}
		sum = fold32(sum, frame)
	}
	return sum
}

func fold32(seed uint32, b []byte) uint32 {
	for _, c := range b {
		seed = (seed << 5) | (seed >> 27)
		seed ^= uint32(c)
	}
	return seed
}

// ChecksumStrong returns the SHA-256 of the concatenation of all frames,
// suitable for comparing two journals byte-for-byte.
func ChecksumStrong(recs []Record) [32]byte {
	h := sha256.New()
	for _, rec := range recs {
		frame, err := Encode(rec)
		if err != nil {
			continue
		}
		h.Write(frame)
	}
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

// Batch is a helper that appends many records in journal order, stopping at the
// first error. It does not wrap the appends in one fsync barrier: each Append
// is individually durable. Callers needing one atomic barrier should encode a
// single Record with a composite body instead.
func (j *Journal) Batch(recs []Record) (int, error) {
	n := 0
	for _, rec := range recs {
		if err := j.Append(rec); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// AppendRaw writes a pre-encoded frame and fsyncs. It bypasses Encode so a
// caller that already holds the bytes can avoid re-marshalling.
func (j *Journal) AppendRaw(frame []byte) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if _, err := j.file.Write(frame); err != nil {
		return err
	}
	return j.file.Sync()
}

// Size returns the current journal file size in bytes.
func (j *Journal) Size() (int64, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.file == nil {
		return 0, nil
	}
	if _, err := j.file.Seek(0, 1); err != nil {
		return 0, err
	}
	info, err := j.file.Stat()
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

// FrameCount reports how many complete frames the journal currently holds by
// re-reading the file. It is O(n) but cheap enough for the ops page.
func (j *Journal) FrameCount() (int, error) {
	recs, err := ReplayFile(j.path)
	if err != nil {
		return 0, err
	}
	return len(recs), nil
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

// SplitBody returns the body split at a delimiter byte, used by callers that
// pack multiple payloads into one record body.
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
