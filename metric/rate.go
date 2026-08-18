package metric

// Ratio returns ok/all as a float, guarding against division by zero.
func Ratio(ok, all int64) float64 {
	if all <= 0 {
		return 0
	}
	return float64(ok) / float64(all)
}

// Rate returns the per-second rate given a count and a window in seconds.
func Rate(count int64, windowSec int) float64 {
	if windowSec <= 0 {
		return 0
	}
	return float64(count) / float64(windowSec)
}

// Percent returns n/total as a percentage in [0,100].
func Percent(n, total int64) float64 {
	if total <= 0 {
		return 0
	}
	return float64(n) / float64(total) * 100
}

// Sum returns the total of a named counter slice.
func Sum(values []int64) int64 {
	var t int64
	for _, v := range values {
		t += v
	}
	return t
}

// Max returns the largest value, or 0 for an empty slice.
func Max(values []int64) int64 {
	var m int64
	for _, v := range values {
		if v > m {
			m = v
		}
	}
	return m
}
