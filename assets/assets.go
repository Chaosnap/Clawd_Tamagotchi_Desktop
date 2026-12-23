// Package assets holds the finished pictures and fonts. art/ and the workflow "check" make them; all rights reserved, see LICENSE-ASSETS.md.
package assets

import "embed"

//go:embed gfx/*.png gfx/atlas.json font/*.bin
var FS embed.FS
