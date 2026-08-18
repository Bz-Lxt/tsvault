package digest

// FoldString is the string-input variant of Fold.
func FoldString(s string) uint64 { return Fold(Short(s, 64)) }

// XorPair returns a stable 64-bit mix of two fingerprints by XOR, which
// preserves order-independence for set-key hashing.
func XorPair(a, b uint64) uint64 { return a ^ b }
