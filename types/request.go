package types

// RangeQuery is the structured form of a Query request. It carries the
// half-open [Start, End) interval, the bucket Step, and the Reducer to apply.
type RangeQuery struct {
	Series   string `json:"series"`
	Start    int64  `json:"start"`
	End      int64  `json:"end"`
	Step     int    `json:"step"`
	Reducer  string `json:"reducer"`
}

// Validate checks that a RangeQuery is well-formed. End may be zero, which
// means "up to the most recent sample".
func (q RangeQuery) Validate() error {
	if !ValidSeriesName(q.Series) {
		return ErrInvalid
	}
	if q.Step <= 0 {
		return ErrInvalid
	}
	if q.End != 0 && q.End <= q.Start {
		return ErrRange
	}
	if !KnownReducer(q.Reducer) {
		return ErrInvalid
	}
	return nil
}

// Bounds returns the (start, end, step) triple the engine passes to the store.
func (q RangeQuery) Bounds() (int64, int64, int) {
	return q.Start, q.End, q.Step
}

// Span returns the covered seconds, or zero when unbounded.
func (q RangeQuery) Span() int64 {
	if q.End <= q.Start {
		return 0
	}
	return q.End - q.Start
}

// BucketCount estimates the number of output buckets.
func (q RangeQuery) BucketCount() int {
	if q.Step <= 0 {
		return 0
	}
	if q.End <= q.Start {
		return 0
	}
	return int((q.End - q.Start) / int64(q.Step))
}

// WriteRequest is the structured HTTP body for /v1/write.
type WriteRequest struct {
	Series string  `json:"series"`
	Points []Point `json:"points"`
}

// Validate checks a write request for shape errors before the engine touches
// the journal.
func (w WriteRequest) Validate() error {
	if !ValidSeriesName(w.Series) {
		return ErrInvalid
	}
	if len(w.Points) == 0 {
		return ErrEmpty
	}
	for _, p := range w.Points {
		if p.Ts <= 0 {
			return ErrInvalid
		}
	}
	return nil
}

// CountPoints sums the per-series point counts.
func CountPoints(reqs []WriteRequest) map[string]int {
	out := map[string]int{}
	for _, r := range reqs {
		out[r.Series] += len(r.Points)
	}
	return out
}

// TotalPoints returns the total point count across requests.
func TotalPoints(reqs []WriteRequest) int {
	var n int
	for _, r := range reqs {
		n += len(r.Points)
	}
	return n
}
