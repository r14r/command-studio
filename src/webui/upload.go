package webui

import (
 "fmt"
 "io"
 "net/http"
 "os"
 "path/filepath"
 "strings"
)
const uploadLimit=32<<20
func(s *Server)upload(w http.ResponseWriter,r *http.Request){
 r.Body=http.MaxBytesReader(w,r.Body,uploadLimit+65536)
 reader,e:=r.MultipartReader();if e!=nil{fail(w,e,400);return}
 part,e:=reader.NextPart();if e!=nil{fail(w,e,400);return};defer part.Close()
 name:=filepath.Base(part.FileName())
 if part.FormName()!="file"||name==""||name=="."||name==".."||strings.ContainsAny(name,"/\\\x00"){fail(w,fmt.Errorf("one file required"),400);return}
 root,e:=filepath.Abs(s.Root);if e!=nil{fail(w,e,500);return}
 // Private directory, never overwrite a file supplied by the user.
 dir,e:=os.MkdirTemp(root,".studio-upload-");if e!=nil{fail(w,e,500);return}
 keep:=false;defer func(){if !keep{_ = os.RemoveAll(dir)}}()
 path:=filepath.Join(dir,name)
 f,e:=os.OpenFile(path,os.O_CREATE|os.O_EXCL|os.O_WRONLY,0600);if e!=nil{fail(w,e,500);return}
 n,e:=io.Copy(f,io.LimitReader(part,uploadLimit+1));closeErr:=f.Close()
 if e!=nil||closeErr!=nil||n>uploadLimit{fail(w,fmt.Errorf("upload failed or exceeds 32 MiB"),400);return}
 if _,e=reader.NextPart();e!=io.EOF{fail(w,fmt.Errorf("exactly one file required"),400);return}
 rel,e:=filepath.Rel(root,path);if e!=nil{fail(w,e,500);return}
 keep=true;jsonOut(w,map[string]string{"path":filepath.ToSlash(rel)})
}

func(s *Server)Upload(w http.ResponseWriter,r *http.Request){s.upload(w,r)}
