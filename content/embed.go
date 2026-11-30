// Package content embeds the curriculum, every Exercise and every Drill.
//
// The content lives under testdata/ so the go tool ignores it: starters are
// deliberately broken and hidden tests only compile alongside them.
package content

import (
	"embed"
	"io/fs"
)

//go:embed all:testdata
var raw embed.FS

// FS is rooted at the content directory: curriculum.toml, exercises/<id>/
// and drills/.
var FS = func() fs.FS {
	sub, err := fs.Sub(raw, "testdata")
	if err != nil {
		panic(err)
	}
	return sub
}()
