package web

import "embed"

// StaticFS holds the embedded frontend files from web/dist
//
//go:embed all:dist
var StaticFS embed.FS
