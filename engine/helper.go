package engine

import "github.com/Bz-Lxt/tsvault/textutil"

// lower normalizes a series name for storage so "CPU" and "cpu" collapse to
// the same series. The HTTP layer relies on this so route paths are stable.
func lower(s string) string { return textutil.Lower(s) }

func normalizeName(name string) string { return lower(name) }
