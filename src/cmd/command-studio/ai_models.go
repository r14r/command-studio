package main

import (
 "fmt"
 "io"
 "os"
 "path/filepath"

 "github.com/r14r/command-studio/src/ai"
)

func printAIModels(out io.Writer,dir string,details bool)error{
 for _,m:=range ai.Models(dir){
  if _,e:=fmt.Fprintf(out,"%s installed=%t %s\n",m.ID,m.Installed,m.File);e!=nil{return e}
  if !details{continue}
  path,e:=ai.ModelPath(dir,m.File);if e!=nil{return e}
  shared,e:=ai.ModelDir();if e!=nil{return e}
  storage:="shared";if path==filepath.Join(dir,"models",m.File)&&path!=filepath.Join(shared,m.File){storage="legacy installation"}else if path!=filepath.Join(shared,m.File){storage="legacy shared"}
  if !m.Installed{storage="not installed"}
  if _,e=fmt.Fprintf(out,"  Path: %s\n  Storage: %s\n  Repository: %s\n",path,storage,m.Repository);e!=nil{return e}
  if info,e:=os.Stat(path);e==nil&&m.Installed{if _,e=fmt.Fprintf(out,"  Size: %d bytes (%.1f MiB)\n",info.Size(),float64(info.Size())/(1024*1024));e!=nil{return e}}
 }
 return nil
}
