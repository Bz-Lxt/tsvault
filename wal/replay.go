package wal

// FilterOp returns the subset of records matching op.
func FilterOp(recs []Record, op string) []Record {
	out := make([]Record, 0, len(recs))
	for _, rec := range recs {
		if rec.Op == op {
			out = append(out, rec)
		}
	}
	return out
}

// LastSeq returns the highest Seq in recs, or 0 when empty.
func LastSeq(recs []Record) uint64 {
	var n uint64
	for _, rec := range recs {
		if rec.Seq > n {
			n = rec.Seq
		}
	}
	return n
}

// FilterSince returns records with Seq >= from.
func FilterSince(recs []Record, from uint64) []Record {
	out := make([]Record, 0, len(recs))
	for _, rec := range recs {
		if rec.Seq >= from {
			out = append(out, rec)
		}
	}
	return out
}

// GroupByOp counts records per op name.
func GroupByOp(recs []Record) map[string]int {
	out := map[string]int{}
	for _, rec := range recs {
		out[rec.Op]++
	}
	return out
}

// Stamps returns the stamp strings in order, deduplicated.
func Stamps(recs []Record) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(recs))
	for _, rec := range recs {
		if rec.Stamp != "" && !seen[rec.Stamp] {
			seen[rec.Stamp] = true
			out = append(out, rec.Stamp)
		}
	}
	return out
}
