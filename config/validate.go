package config

import "strings"

// ValidDir rejects empty, root, and NUL-bearing paths.
func ValidDir(dir string) bool {
	dir = strings.TrimSpace(dir)
	if dir == "" || dir == "/" {
		return false
	}
	return !strings.Contains(dir, "\x00")
}

// ValidAddr requires a port and no embedded whitespace.
func ValidAddr(addr string) bool {
	return strings.Contains(addr, ":") && !strings.Contains(addr, " ")
}

// CleanAddr trims whitespace and returns ":8080" when empty.
func CleanAddr(addr string) string {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return ":8080"
	}
	return addr
}
