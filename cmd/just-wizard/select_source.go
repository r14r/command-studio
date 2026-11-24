package main

import (
 "context"
 "fmt"
 "os/exec"
 "regexp"
 "strings"
 "time"
)

// Source recipes are deliberately limited to options-* commands. These are
// regular Just recipes in the current project and should be trusted just as
// ordinary project commands are. No shell is involved in command execution.
var sourceNamePattern=regexp.MustCompile(`^options-[a-z0-9][a-z0-9-]*$`)

func resolveParameterSources(r recipe,root,justfile string,all []recipe)(recipe,error){
 debugLog("resolve selectors recipe=%q cwd=%q justfile=%q",r.Name,root,justfile)
 resolved:=r
 resolved.Params=append([]parameter(nil),r.Params...)
 known:=map[string]bool{}
 for _,item:=range all{known[item.Name]=true}
 for i:=range resolved.Params{
  p:=&resolved.Params[i]
  if p.UI.Source==""{continue}
  if len(p.UI.Options)>0{return r,fmt.Errorf("%s: use either source= or options=, not both",p.Name)}
  source:=p.UI.Source
  if !sourceNamePattern.MatchString(source)||!known[source]||source==r.Name{
   return r,fmt.Errorf("%s: invalid or unknown selector source %q",p.Name,source)
  }
  debugLog("resolve parameter=%q source=%q",p.Name,source)
  choices,err:=runSourceRecipe(root,justfile,source)
  if err!=nil{return r,fmt.Errorf("%s: %w",p.Name,err)}
  debugLog("resolved parameter=%q source=%q choices=%d values=%q",p.Name,source,len(choices),choices)
  p.UI.Options=choices
 }
 return resolved,nil
}

func runSourceRecipe(root,justfile,source string)([]string,error){
 if !sourceNamePattern.MatchString(source){return nil,fmt.Errorf("invalid selector source %q",source)}
 ctx,cancel:=context.WithTimeout(context.Background(),8*time.Second)
 defer cancel()
 // Do not use --quiet: Just suppresses recipe stdout as well as command echoes.
 // Source recipes need stdout to provide one selectable value per line.
 command:=exec.CommandContext(ctx,"just","--justfile",justfile,"--working-directory",root,"--",source)
 command.Dir=root
 debugLog("selector command=just --justfile %q --working-directory %q -- %s cwd=%q timeout=8s",justfile,root,source,root)
 out,err:=command.Output()
 debugLog("selector exit source=%q err=%v stdoutBytes=%d",source,err,len(out))
 debugOutput("selector stdout",out)
 if ctx.Err()!=nil{return nil,fmt.Errorf("selector %s timed out: %w",source,ctx.Err())}
 if err!=nil{
  if e,ok:=err.(*exec.ExitError);ok{debugOutput("selector stderr",e.Stderr);return nil,fmt.Errorf("selector %s failed: %w: %s",source,err,strings.TrimSpace(string(e.Stderr)))}
  return nil,fmt.Errorf("selector %s failed: %w",source,err)
 }
 if len(out)>65536{return nil,fmt.Errorf("selector %s output exceeds 64 KiB",source)}
 choices:=[]string{};seen:=map[string]bool{}
 for _,raw:=range strings.Split(string(out),"\n"){
  v:=strings.TrimSpace(raw)
  if v==""{continue}
  if strings.ContainsAny(v,"\x00\r\t"){return nil,fmt.Errorf("selector %s returned an invalid value",source)}
  if !seen[v]{seen[v]=true;choices=append(choices,v)}
  if len(choices)>500{return nil,fmt.Errorf("selector %s returned too many choices",source)}
 }
 if len(choices)==0{debugLog("selector=%q parsed no choices; raw stdout=%q",source,string(out));return nil,fmt.Errorf("selector %s returned no choices (run with --debug to inspect stdout)",source)}
 return choices,nil
}
