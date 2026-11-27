//go:build !embedded_ui

package webui

import "io/fs"

var embeddedFrontend fs.FS
