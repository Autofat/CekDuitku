// Package migrations menyimpan file SQL berurutan (001_, 002_, ...) yang di-embed ke binary.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
