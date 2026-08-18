package textutil

// Chunk splits body into size-byte slices. size <= 0 defaults to 4096.
func Chunk(body []byte, size int) [][]byte {
	if size <= 0 {
		size = 4096
	}
	if len(body) == 0 {
		return nil
	}
	out := make([][]byte, 0, (len(body)+size-1)/size)
	for i := 0; i < len(body); i += size {
		j := i + size
		if j > len(body) {
			j = len(body)
		}
		part := make([]byte, j-i)
		copy(part, body[i:j])
		out = append(out, part)
	}
	return out
}

// Concat joins byte slices without a leading allocation pass.
func Concat(parts [][]byte) []byte {
	n := 0
	for _, p := range parts {
		n += len(p)
	}
	out := make([]byte, 0, n)
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// Pad left-pads s with c to reach width.
func Pad(s string, c byte, width int) string {
	if len(s) >= width {
		return s
	}
	out := make([]byte, width)
	for i := range out {
		out[i] = c
	}
	copy(out[width-len(s):], s)
	return string(out)
}

// Lines splits a body into newline-terminated lines without trailing empties.
func Lines(body string) []string {
	if body == "" {
		return nil
	}
	out := []string{}
	start := 0
	for i := 0; i < len(body); i++ {
		if body[i] == '\n' {
			line := body[start:i]
			if len(line) > 0 && line[len(line)-1] == '\r' {
				line = line[:len(line)-1]
			}
			out = append(out, line)
			start = i + 1
		}
	}
	if start < len(body) {
		out = append(out, body[start:])
	}
	return out
}
