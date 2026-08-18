package clock

import "time"

const layout = "2006-01-02 15:04:05"

// Format renders a time as a second-precision Beijing wall-clock string.
// The zero time formats as the empty string so unset columns stay nullable.
func Format(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(Zone()).Format(layout)
}

// Parse is the inverse of Format. An empty string parses to the zero time.
func Parse(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	return time.ParseInLocation(layout, s, Zone())
}

// Since returns now.Sub(t), guarding against zero operands so callers do not
// need to special-case unset stamps.
func Since(now, t time.Time) time.Duration {
	if t.IsZero() || now.IsZero() {
		return 0
	}
	return now.Sub(t)
}

// AddSeconds returns t advanced by sec seconds; sec == 0 is a no-op so the
// common "no offset" path keeps the original instant identity.
func AddSeconds(t time.Time, sec int) time.Time {
	if sec == 0 {
		return t
	}
	return t.Add(time.Duration(sec) * time.Second)
}

// Zone returns the fixed Asia/Shanghai location.
func Zone() *time.Location {
	return time.FixedZone("CST", int(Offset.Seconds()))
}

// UnixOf returns the unix-second truncation of t, treating the zero time as 0.
func UnixOf(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Unix()
}

// FromUnix converts a unix-second value into a Beijing-zone time.
func FromUnix(sec int64) time.Time {
	if sec <= 0 {
		return time.Time{}
	}
	return time.Unix(sec, 0).In(Zone())
}

// AlignFloor truncates t down to a multiple of step seconds.
func AlignFloor(t time.Time, step int) time.Time {
	if step <= 0 {
		return t
	}
	u := t.Unix()
	u -= u % int64(step)
	return time.Unix(u, 0).In(Zone())
}

// AlignCeil rounds t up to the next multiple of step seconds.
func AlignCeil(t time.Time, step int) time.Time {
	if step <= 0 {
		return t
	}
	u := t.Unix()
	if r := u % int64(step); r != 0 {
		u += int64(step) - r
	}
	return time.Unix(u, 0).In(Zone())
}
