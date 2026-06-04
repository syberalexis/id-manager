// Package web embeds the built React single-page app so the whole UI ships inside the Go binary.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var distFiles embed.FS

// DistFS returns the built SPA rooted at its top level (so "index.html" resolves directly), or an
// error if the build is missing.
func DistFS() (fs.FS, error) {
	return fs.Sub(distFiles, "dist")
}
