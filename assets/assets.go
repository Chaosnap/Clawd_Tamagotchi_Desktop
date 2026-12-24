// Package assets holds the finished pictures and fonts. art/ and the workflow "check" make them; all rights reserved, see LICENSE-ASSETS.md.
package assets

import "embed"

//go:embed gfx/*.png gfx/atlas.json font/*.bin icon/icon16.png icon/icon32.png icon/icon48.png icon/icon128.png
var FS embed.FS
