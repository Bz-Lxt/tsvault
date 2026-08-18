package digest

import "hash"

// Chain accumulates several byte slices into one SHA-256 digest. It is the
// building block for deterministic id generation over composite inputs.
type Chain struct {
	h hash.Hash
}

func NewChain() *Chain { return &Chain{h: Hasher()} }

func (c *Chain) Add(b []byte) *Chain {
	c.h.Write(b)
	return c
}

func (c *Chain) AddString(s string) *Chain {
	c.h.Write([]byte(s))
	return c
}

func (c *Chain) AddUint64(n uint64) *Chain {
	var buf [8]byte
	for i := 0; i < 8; i++ {
		buf[i] = byte(n >> (8 * (7 - i)))
	}
	c.h.Write(buf[:])
	return c
}

// Sum returns the hex digest and resets the chain for reuse.
func (c *Chain) Sum() string {
	out := c.h.Sum(nil)
	c.h.Reset()
	return hexEncode(out)
}

func (c *Chain) Reset() { c.h.Reset() }
