//go:build embedded_ui

package webui

import (
 "embed"
 "io/fs"
)

//go:embed all:public
var public embed.FS

var embeddedFrontend = mustPublic()
func mustPublic() fs.FS {
 files,err:=fs.Sub(public,"public")
 if err!=nil{panic(err)}
 return files
}
