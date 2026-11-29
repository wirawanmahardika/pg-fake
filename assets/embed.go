package assets

import "embed"

// FS embeds compiled CSS and local JS assets into the single binary.
//
//go:embed css/app.css js/*.js
var FS embed.FS
