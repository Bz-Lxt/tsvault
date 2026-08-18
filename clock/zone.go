package clock

// Name returns the IANA timezone name backing the Beijing clock.
func Name() string { return "Asia/Shanghai" }

// Label returns the short display label for the timezone.
func Label() string { return "CST" }

// OffsetSeconds returns the GMT+8 offset in seconds.
func OffsetSeconds() int { return int(Offset.Seconds()) }
