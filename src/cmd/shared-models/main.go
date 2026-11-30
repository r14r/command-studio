// Command shared-models exposes the shared directory contract to repository recipes.
package main

import (
 "fmt"
 "io"
 "os"
 "sort"

 "github.com/r14r/command-studio/src/ai"
)

func run(args []string,out io.Writer)error{
 if len(args)!=1||(args[0]!="show"&&args[0]!="init"){return fmt.Errorf("usage: shared-models show|init")}
 dirs,e:=ai.ModelDirectories();if e!=nil{return e}
 keys:=make([]string,0,len(dirs));for key:=range dirs{keys=append(keys,key)};sort.Strings(keys)
 for _,key:=range keys{
  path:=dirs[key]
  if args[0]=="init"{if e:=os.MkdirAll(path,0755);e!=nil{return fmt.Errorf("%s: %w",key,e)}}
  status:="MISSING"
  if info,e:=os.Stat(path);e==nil{if info.IsDir(){status="OK"}else{status="NOT A DIRECTORY"}}else if !os.IsNotExist(e){return fmt.Errorf("%s: %w",key,e)}
  if _,e:=fmt.Fprintf(out,"%-28s %s [%s]\n",key,path,status);e!=nil{return e}
 }
 return nil
}
func main(){if e:=run(os.Args[1:],os.Stdout);e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}}
