package wal

import "encoding/json"

// DumpJSON serializes records as a JSON array.
func DumpJSON(recs []Record) ([]byte, error) { return json.Marshal(recs) }

// DumpIndented serializes records as pretty JSON.
func DumpIndented(recs []Record) ([]byte, error) { return json.MarshalIndent(recs, "", "  ") }

// CountByOp reports how many records each op contributed.
func CountByOp(recs []Record) map[string]int { return GroupByOp(recs) }

// SeqRange returns (first, last) sequence numbers.
func SeqRange(recs []Record) (uint64, uint64) {
	if len(recs) == 0 {
		return 0, 0
	}
	first := recs[0].Seq
	last := recs[0].Seq
	for _, rec := range recs[1:] {
		if rec.Seq < first {
			first = rec.Seq
		}
		if rec.Seq > last {
			last = rec.Seq
		}
	}
	return first, last
}
