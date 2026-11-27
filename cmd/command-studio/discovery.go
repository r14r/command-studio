package main
import (
 "context"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "sort"
 "strings"
 "time"
 "github.com/r14r/command-studio/internal/model"
 "github.com/r14r/command-studio/internal/justfile"
 "github.com/r14r/command-studio/internal/executor"
)
type parameter = model.Parameter
type recipe = model.Recipe
func decodeRecipes(data []byte)([]recipe,error){return justfile.DecodeRecipes(data)}
func recipeGroups(rs []recipe)[]string{m:=map[string]bool{};var out []string;for _,r:=range rs{if r.Hidden{continue};if !m[r.Group]{out=append(out,r.Group);m[r.Group]=true}};sort.Strings(out);return out}
func loadProject(root,file string)(string,string,[]recipe,error){
 dir,jf,rs,err:=loadNativeProject(root,file);if err!=nil{return dir,jf,nil,err}
 path:=configPath(dir,jf);if err=rejectLegacyCatalog(dir,path);err!=nil{return dir,jf,nil,err};cfg,err:=readStudioConfig(path);if err!=nil{return dir,jf,nil,err};if err=rejectLegacySidecars(jf,cfg);err!=nil{return dir,jf,nil,err};if cfg!=nil{rs=applyStudioConfig(rs,cfg)}
 return dir,jf,rs,nil
}
func loadNativeProject(root,file string)(string,string,[]recipe,error){
 debugLog("discover start root=%q explicit justfile=%q",root,file)
 abs,err:=filepath.Abs(root);if err!=nil{return "","",nil,err}
 if file==""{entries,e:=os.ReadDir(abs);if e!=nil{return "","",nil,e};for _,n:=range []string{"justfile",".justfile"}{for _,entry:=range entries{if !entry.IsDir()&&strings.EqualFold(entry.Name(),n){file=entry.Name();break}};if file!=""{break}};if file==""{return "","",nil,fmt.Errorf("no justfile in %s",abs)}}
 if !filepath.IsAbs(file){file=filepath.Join(abs,file)}
 debugLog("discover resolved root=%q justfile=%q",abs,file)
 ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,"just","--justfile",file,"--working-directory",abs,"--dump","--dump-format","json");cmd.Dir=abs
 debugLog("discover command=just --justfile %q --working-directory %q --dump --dump-format json",file,abs)
 out,err:=cmd.Output();debugLog("discover exit err=%v stdoutBytes=%d",err,len(out));if err!=nil{if e,ok:=err.(*exec.ExitError);ok{return "","",nil,fmt.Errorf("Just discovery: %s",e.Stderr)};return "","",nil,err}
 rs,err:=decodeRecipes(out);if err!=nil{return abs,file,nil,err};data,err:=os.ReadFile(file);if err!=nil{return abs,file,nil,err};rs=applyMetadata(rs,data);debugLog("discover recipes=%d sourceBytes=%d",len(rs),len(data));return abs,file,rs,nil
}
func recipeArgs(r recipe,values []string)([]string,error){return executor.Arguments(r,values)}
func commandPreview(args []string)string{return executor.Preview(args)}
func risk(name string)string{return executor.Risk(name)}
func orderedRecipeGroups(rs []recipe,groups map[string]studioGroup)[]string{
 out:=recipeGroups(rs)
 sort.SliceStable(out,func(i,j int)bool{return groups[out[i]].Order<groups[out[j]].Order})
 return out
}
