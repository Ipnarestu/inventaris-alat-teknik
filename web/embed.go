package web

import (
	"embed"
	"io/fs"
)

//go:embed dist
var distFS embed.FS

// DistFS mengembalikan filesystem hasil build frontend dari folder dist.
func DistFS() (fs.FS, error) {
	return fs.Sub(distFS, "dist")
}
