// Package schemas provides the authoritative configuration schema to the CLI.
package schemas

import _ "embed"

//go:embed studio.schema.json
var Studio string
