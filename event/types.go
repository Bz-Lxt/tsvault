package event

const (
	KindWrite   = "write"
	KindQuery   = "query"
	KindRollup  = "rollup"
	KindExpire   = "expire"
	KindRestore = "restore"
	KindOpen    = "open"
	KindClose   = "close"
)

// Note is a structured note prefix for events the ops page renders.
type Note struct {
	Series string
	Window int
	Count  int
}

func (n Note) String() string {
	out := n.Series
	if n.Window > 0 {
		out += "|" + itoa(n.Window)
	}
	if n.Count > 0 {
		out += "|" + itoa(n.Count)
	}
	return out
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	buf := [20]byte{}
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
