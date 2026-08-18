package types

const (
	StatusQueued   = "queued"
	StatusWritten  = "written"
	StatusRolled   = "rolled"
	StatusExpired  = "expired"
	StatusRestored = "restored"

	StatusNotFound  = "not_found"
	StatusInvalid   = "invalid"
	StatusQuota     = "quota"
	StatusCanceled  = "canceled"
	StatusConflict  = "conflict"
	StatusEmpty     = "empty"
	StatusRange     = "range"
	StatusCorrupt   = "corrupt"
)

const (
	ReducerLast   = "last"
	ReducerFirst  = "first"
	ReducerSum    = "sum"
	ReducerCount  = "count"
	ReducerMin    = "min"
	ReducerMax    = "max"
	ReducerAvg    = "avg"
)

// KnownReducer reports whether r names a supported aggregation reducer.
func KnownReducer(r string) bool {
	switch r {
	case ReducerLast, ReducerFirst, ReducerSum, ReducerCount,
		ReducerMin, ReducerMax, ReducerAvg:
		return true
	default:
		return false
	}
}

// KnownStatus reports whether s names a supported point/series status.
func KnownStatus(s string) bool {
	switch s {
	case StatusQueued, StatusWritten, StatusRolled, StatusExpired, StatusRestored:
		return true
	default:
		return false
	}
}
