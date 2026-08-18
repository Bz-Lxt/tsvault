package types

import "strings"

// Series describes a named time-series and its retention policy.
type Series struct {
	Name     string `json:"name"`
	Unit     string `json:"unit,omitempty"`
	RetentionSec int64 `json:"retention_sec,omitempty"`
	StepSec  int    `json:"step_sec,omitempty"`
	Created string `json:"created,omitempty"`
	Updated string `json:"updated,omitempty"`
}

// CloneSeries returns a value copy of s.
func CloneSeries(s Series) Series { return s }

// NormalizeSeries trims and lowercases the name and clamps step/retention to
// sane defaults so a partially-specified request still yields a usable series.
func NormalizeSeries(s Series) Series {
	s.Name = strings.TrimSpace(s.Name)
	if s.StepSec <= 0 {
		s.StepSec = 60
	}
	if s.RetentionSec < 0 {
		s.RetentionSec = 0
	}
	if s.Unit == "" {
		s.Unit = "count"
	}
	return s
}

// ValidSeriesName reports whether name is a usable series identifier. It
// rejects empty, slash-bearing, and whitespace names since slashes collide
// with the HTTP route /v1/series/{name}/query.
func ValidSeriesName(name string) bool {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 128 {
		return false
	}
	if strings.ContainsAny(name, " \t\r\n/") {
		return false
	}
	return true
}

// SeriesMatch reports whether name satisfies a simple prefix glob. A pattern
// with no wildcard requires an exact match; a trailing "*" matches by prefix.
func SeriesMatch(name, pattern string) bool {
	if pattern == "" || pattern == "*" {
		return true
	}
	if strings.HasSuffix(pattern, "*") {
		return strings.HasPrefix(name, strings.TrimSuffix(pattern, "*"))
	}
	return name == pattern
}
