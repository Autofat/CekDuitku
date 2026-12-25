// Package web menyertakan file frontend ke dalam binary, jadi server rumah cukup menjalankan satu file.
package web

import (
	"embed"
	"io/fs"
)

//go:embed index.html manifest.json sw.js js static
var files embed.FS

func FS() fs.FS { return files }
