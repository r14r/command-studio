// Package prompts provides the project integration prompt.
package prompts

import (
 "fmt"
 "io"
 "strings"
 _ "embed"

 "github.com/r14r/command-studio/schemas"
)

//go:embed studio-config.md
var studio string

// WriteStudio writes the complete Markdown prompt and its authoritative schema.
func WriteStudio(w io.Writer) error {
 _,err:=fmt.Fprintf(w,"%s\n\n```json\n%s\n```\n",strings.TrimRight(studio,"\n"),strings.TrimRight(schemas.Studio,"\n"))
 return err
}
