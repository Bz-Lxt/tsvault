package wal

// MergeSorted interleaves two ascending-by-seq record slices into one. It
// assumes both inputs are already sorted by Seq and drops duplicates by
// keeping the first occurrence of each Seq.
func MergeSorted(a, b []Record) []Record {
	out := make([]Record, 0, len(a)+len(b))
	seen := map[uint64]bool{}
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		switch {
		case a[i].Seq < b[j].Seq:
			if !seen[a[i].Seq] {
				out = append(out, a[i])
				seen[a[i].Seq] = true
			}
			i++
		case a[i].Seq > b[j].Seq:
			if !seen[b[j].Seq] {
				out = append(out, b[j])
				seen[b[j].Seq] = true
			}
			j++
		default:
			if !seen[a[i].Seq] {
				out = append(out, a[i])
				seen[a[i].Seq] = true
			}
			i++
			j++
		}
	}
	for ; i < len(a); i++ {
		if !seen[a[i].Seq] {
			out = append(out, a[i])
			seen[a[i].Seq] = true
		}
	}
	for ; j < len(b); j++ {
		if !seen[b[j].Seq] {
			out = append(out, b[j])
			seen[b[j].Seq] = true
		}
	}
	return out
}

// Diff returns records present in a but not in b, by Seq.
func Diff(a, b []Record) []Record {
	bset := map[uint64]bool{}
	for _, r := range b {
		bset[r.Seq] = true
	}
	out := make([]Record, 0, len(a))
	for _, r := range a {
		if !bset[r.Seq] {
			out = append(out, r)
		}
	}
	return out
}

// Window returns records with Seq in [from, to].
func Window(recs []Record, from, to uint64) []Record {
	out := make([]Record, 0, len(recs))
	for _, r := range recs {
		if r.Seq >= from && (to == 0 || r.Seq <= to) {
			out = append(out, r)
		}
	}
	return out
}

// Partition splits records by op into a map.
func Partition(recs []Record) map[string][]Record {
	out := map[string][]Record{}
	for _, r := range recs {
		out[r.Op] = append(out[r.Op], r)
	}
	return out
}

// IsMonotonic reports whether Seq values strictly increase.
func IsMonotonic(recs []Record) bool {
	var last uint64
	for i, r := range recs {
		if i > 0 && r.Seq <= last {
			return false
		}
		last = r.Seq
	}
	return true
}

// Summary is the digest the ops page renders for the journal.
type Summary struct {
	Records  int
	FirstSeq uint64
	LastSeq  uint64
	Ops      map[string]int
	Gaps     int
}

// Summarize builds a one-shot summary of a record slice.
func Summarize(recs []Record) Summary {
	s := Summary{Records: len(recs), Ops: GroupByOp(recs)}
	if len(recs) == 0 {
		return s
	}
	s.FirstSeq, s.LastSeq = SeqRange(recs)
	var last uint64
	for i, r := range recs {
		if i > 0 && r.Seq > last+1 {
			s.Gaps++
		}
		last = r.Seq
	}
	return s
}
