package assets

import "embed"

//go:embed css js *.png *.ico
var Files embed.FS
