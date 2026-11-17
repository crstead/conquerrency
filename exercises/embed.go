// Package exercises embeds the curriculum and every exercise.
//
// The content lives under testdata/ so the go tool ignores it: starters are
// deliberately broken and hidden tests only compile alongside them.
package exercises

import (
	"embed"
	"io/fs"
)

//go:embed all:testdata
var raw embed.FS

// FS is rooted at the content directory: curriculum.toml plus one
// directory per exercise.
var FS = func() fs.FS {
	sub, err := fs.Sub(raw, "testdata")
	if err != nil {
		panic(err)
	}
	return sub
}()
