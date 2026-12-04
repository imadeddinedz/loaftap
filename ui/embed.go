// Package ui embeds the self-contained single-page application assets for the
// loaftap loopback diagnostic viewer.
package ui

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var distFS embed.FS

// DistFS returns the embedded static SPA filesystem rooted at dist.
func DistFS() (fs.FS, error) {
	return fs.Sub(distFS, "dist")
}
