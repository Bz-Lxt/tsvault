// Package web embeds the operations page so the single binary serves it
// without any on-disk asset dependency. The HTTP layer mounts it at "/".
package web

import "embed"

// FS holds the embedded static assets.
//
//go:embed index.html
var FS embed.FS

// IndexHTML returns the operations page bytes.
func IndexHTML() ([]byte, error) {
	return FS.ReadFile("index.html")
}
