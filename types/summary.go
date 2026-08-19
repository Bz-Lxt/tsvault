package types

// Summary is the Query result: the downsampled buckets plus the residual
// counters the ops page renders.
type Summary struct {
	Series  string   `json:"series"`
	Start   int64    `json:"start"`
	End     int64    `json:"end"`
	Step    int      `json:"step"`
	Reducer string   `json:"reducer"`
	Buckets []Bucket `json:"buckets"`
	Sampled int      `json:"sampled"`
	// Head is the value of the block that begins at or before the query start,
	// carried forward so a plotting client can seed the leading partial window
	// instead of rendering a gap before the first aligned block.
	Head float64 `json:"head,omitempty"`
}

// Values projects the buckets through the reducer as a flat value series,
// which is what a plotting client usually wants.
func (s Summary) Values() []float64 {
	out := make([]float64, 0, len(s.Buckets))
	for _, b := range s.Buckets {
		out = append(out, b.Reduce(s.Reducer))
	}
	return out
}

// Times returns the start timestamp of each bucket in order.
func (s Summary) Times() []int64 {
	out := make([]int64, 0, len(s.Buckets))
	for _, b := range s.Buckets {
		out = append(out, b.Start)
	}
	return out
}

// Span reports the covered wall-clock seconds, or zero if unbounded.
func (s Summary) Span() int64 {
	if s.End <= s.Start {
		return 0
	}
	return s.End - s.Start
}
