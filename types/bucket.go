package types

// Bucket is one downsampled interval produced by Query. It aggregates all
// raw points whose timestamp fell in [Start, Start+Step).
type Bucket struct {
	Start int64   `json:"start"`
	End   int64   `json:"end"`
	Count int     `json:"count"`
	Sum   float64 `json:"sum"`
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
	First float64 `json:"first"`
	Last  float64 `json:"last"`
}

// Reduce returns the aggregate value for the bucket according to the named
// reducer. Unknown reducers fall back to Last so a query never returns empty.
func (b Bucket) Reduce(reducer string) float64 {
	switch reducer {
	case ReducerSum:
		return b.Sum
	case ReducerCount:
		return float64(b.Count)
	case ReducerMin:
		return b.Min
	case ReducerMax:
		return b.Max
	case ReducerFirst:
		return b.First
	case ReducerAvg:
		if b.Count == 0 {
			return 0
		}
		return b.Sum / float64(b.Count)
	default:
		return b.Last
	}
}

// Empty reports whether the bucket received no points.
func (b Bucket) Empty() bool { return b.Count == 0 }

// RollupBlock is a precomputed aggregate over a window of raw points, stored
// durably so Query can serve coarse ranges without scanning raw samples.
type RollupBlock struct {
	Series   string  `json:"series"`
	Start    int64   `json:"start"`
	End      int64   `json:"end"`
	Count    int     `json:"count"`
	Sum      float64 `json:"sum"`
	Min      float64 `json:"min"`
	Max      float64 `json:"max"`
	First    float64 `json:"first"`
	Last     float64 `json:"last"`
	Window   int     `json:"window"`
	Stamp    string  `json:"stamp"`
}

// ToBucket projects a stored rollup block into the Bucket shape Query emits.
func (r RollupBlock) ToBucket() Bucket {
	return Bucket{
		Start: r.Start, End: r.End, Count: r.Count,
		Sum: r.Sum, Min: r.Min, Max: r.Max, First: r.First, Last: r.Last,
	}
}

// MergeBlock folds another block's aggregates into r. Both blocks must cover
// the same window boundary; the caller is responsible for ordering.
func (r *RollupBlock) MergeBlock(o RollupBlock) {
	if r.Count == 0 {
		*r = o
		return
	}
	r.Count += o.Count
	r.Sum += o.Sum
	if o.Min < r.Min {
		r.Min = o.Min
	}
	if o.Max > r.Max {
		r.Max = o.Max
	}
	r.Last = o.Last
}
