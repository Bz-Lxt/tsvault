package types

import "errors"

var (
	ErrNotFound  = errors.New("not found")
	ErrInvalid   = errors.New("invalid")
	ErrQuota     = errors.New("quota")
	ErrCanceled  = errors.New("canceled")
	ErrConflict  = errors.New("conflict")
	ErrEmpty     = errors.New("empty")
	ErrRange     = errors.New("range")
	ErrCorrupt   = errors.New("corrupt")
)

// Sentinel returns the canonical error for a status string, or nil for an
// empty status. It keeps the HTTP layer free of a switch over every name.
func Sentinel(status string) error {
	switch status {
	case StatusNotFound:
		return ErrNotFound
	case StatusInvalid:
		return ErrInvalid
	case StatusQuota:
		return ErrQuota
	case StatusCanceled:
		return ErrCanceled
	case StatusConflict:
		return ErrConflict
	case StatusEmpty:
		return ErrEmpty
	case StatusRange:
		return ErrRange
	case StatusCorrupt:
		return ErrCorrupt
	default:
		return nil
	}
}

// IsCancel reports whether err is the canceled sentinel. Callers use this to
// distinguish a context-canceled write from a genuine store failure.
func IsCancel(err error) bool { return err == ErrCanceled }
