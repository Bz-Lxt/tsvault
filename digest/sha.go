package digest

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"hash"
)

// SumBytes returns the hex SHA-256 digest of b.
func SumBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// SumString returns the hex SHA-256 digest of s.
func SumString(s string) string {
	return SumBytes([]byte(s))
}

// Short returns the first n characters of the hex digest, capped to 64.
func Short(s string, n int) string {
	if n <= 0 {
		n = 16
	}
	if n > 64 {
		n = 64
	}
	return SumString(s)[:n]
}

// SumUint64 folds a 64-bit integer into an 8-byte digest without allocating a
// string: the caller can chain it into a larger hash via NewChain.
func SumUint64(n uint64) []byte {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], n)
	d := sha256.Sum256(buf[:])
	return d[:]
}

// Hasher returns a reusable sha256 hash so callers avoid per-call allocation.
func Hasher() hash.Hash { return sha256.New() }
