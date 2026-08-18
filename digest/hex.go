package digest

import "encoding/hex"

func hexEncode(b []byte) string { return hex.EncodeToString(b) }

func hexDecode(s string) ([]byte, error) { return hex.DecodeString(s) }

// Fold takes the high 64 bits of a hex digest as a non-cryptographic 64-bit
// fingerprint, useful for sharding or quick equality checks.
func Fold(hex string) uint64 {
	if len(hex) < 16 {
		return 0
	}
	var n uint64
	for i := 0; i < 16; i++ {
		c := hex[i]
		var v uint64
		switch {
		case c >= '0' && c <= '9':
			v = uint64(c - '0')
		case c >= 'a' && c <= 'f':
			v = uint64(c-'a') + 10
		case c >= 'A' && c <= 'F':
			v = uint64(c-'A') + 10
		default:
			return 0
		}
		n = (n << 4) | v
	}
	return n
}
