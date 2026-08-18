package wal

// Verify checks that record sequence numbers are strictly increasing and that
// every record has a non-empty op. It returns the first problem found, or nil.
func Verify(recs []Record) error {
	var last uint64
	for i, rec := range recs {
		if rec.Op == "" {
			return verifyErr(i, "empty op")
		}
		if i > 0 && rec.Seq <= last {
			return verifyErr(i, "non-monotonic seq")
		}
		last = rec.Seq
	}
	return nil
}

// ConsistencyReport summarizes structural properties of a journal read.
type ConsistencyReport struct {
	Records   int
	Ops       map[string]int
	FirstSeq  uint64
	LastSeq   uint64
	Gaps      int
}

// Inspect builds a consistency report, counting sequence gaps larger than 1.
func Inspect(recs []Record) ConsistencyReport {
	rep := ConsistencyReport{Ops: GroupByOp(recs), Records: len(recs)}
	if len(recs) == 0 {
		return rep
	}
	rep.FirstSeq, rep.LastSeq = SeqRange(recs)
	var last uint64
	for i, rec := range recs {
		if i > 0 && rec.Seq > last+1 {
			rep.Gaps++
		}
		last = rec.Seq
	}
	return rep
}

func verifyErr(idx int, msg string) error {
	return &verifyError{idx: idx, msg: msg}
}

type verifyError struct {
	idx int
	msg string
}

func (e *verifyError) Error() string {
	return "wal verify at " + itoa(e.idx) + ": " + e.msg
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
