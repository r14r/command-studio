package webui

import (
 "fmt"
 "io/fs"
 "net/http"
 "os"
 "path/filepath"
)

func frontendHandler(static string) http.Handler {
 if static != "" { return http.FileServer(http.Dir(static)) }
 if embeddedFrontend != nil { return http.FileServer(http.FS(embeddedFrontend)) }
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){http.Error(w,"Frontend not embedded; run just build or use --static",http.StatusServiceUnavailable)})
}
func validateFrontend(static string) error {
 if static!="" { if _,err:=os.Stat(filepath.Join(static,"index.html"));err!=nil{return fmt.Errorf("invalid static directory: %w",err)};return nil }
 if embeddedFrontend==nil{return fmt.Errorf("frontend not embedded; run just build or use --static")}
 if _,err:=fs.Stat(embeddedFrontend,"index.html");err!=nil{return fmt.Errorf("invalid embedded frontend: %w",err)}
 return nil
}

func HasFrontend()bool{return embeddedFrontend!=nil}
func Frontend()http.Handler{return frontendHandler("")}
