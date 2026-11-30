package assets

import "embed"

// FS embeds compiled CSS, local JS, and image assets into the single binary.
//
//go:embed css/app.css js/*.js img/*
var FS embed.FS
