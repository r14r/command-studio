package resolver
import("context";"fmt";"os/exec";"regexp";"strings";"time";"github.com/r14r/command-studio/src/executor";"github.com/r14r/command-studio/src/model")
// Source recipes are deliberately limited to options-* commands. These are
// regular Just recipes in the current project and should be trusted just as
// ordinary project commands are. No shell is involved in command execution.
const DefaultSourceTimeout = 30*time.Second

var SourceNamePattern=regexp.MustCompile(`^options-[a-z0-9][a-z0-9-]*$`)

func Resolve(r model.Recipe,root,justfile string,all []model.Recipe,log func(string,...any),output func(string,[]byte))(model.Recipe,error){
 if log==nil{log=func(string,...any){}};if output==nil{output=func(string,[]byte){}}
 log("resolve selectors recipe=%q cwd=%q justfile=%q",r.Name,root,justfile)
 resolved:=r
 resolved.Params=append([]model.Parameter(nil),r.Params...)
 known:=map[string]bool{}
 for _,item:=range all{known[item.Name]=true}
 for i:=range resolved.Params{
  p:=&resolved.Params[i]
  if p.UI.Source==""{continue}
  if len(p.UI.Options)>0{return r,fmt.Errorf("%s: use either source= or options=, not both",p.Name)}
  source:=p.UI.Source
  if !SourceNamePattern.MatchString(source)||!known[source]||source==r.Name{
   return r,fmt.Errorf("%s: invalid or unknown selector source %q",p.Name,source)
  }
  log("resolve parameter=%q source=%q",p.Name,source)
  choices,err:=RunSource(root,justfile,source,log,output)
  if err!=nil{return r,fmt.Errorf("%s: %w",p.Name,err)}
  log("resolved parameter=%q source=%q choices=%d values=%q",p.Name,source,len(choices),choices)
  p.UI.Options=choices
 }
 return resolved,nil
}

func RunSource(root,justfile,source string,log func(string,...any),output func(string,[]byte))([]string,error){
 if log==nil{log=func(string,...any){}};if output==nil{output=func(string,[]byte){}}
 if !SourceNamePattern.MatchString(source){return nil,fmt.Errorf("invalid selector source %q",source)}
 return runSourceWithTimeout(root,justfile,source,log,output,DefaultSourceTimeout)
}

func runSourceWithTimeout(root,justfile,source string,log func(string,...any),output func(string,[]byte),timeout time.Duration)([]string,error){
 ctx,cancel:=context.WithTimeout(context.Background(),timeout)
 defer cancel()
 // Do not use --quiet: Just suppresses recipe stdout as well as command echoes.
 // Source recipes need stdout to provide one selectable value per line.
 command:=executor.Command(ctx,root,justfile,source)
 command.Dir=root
 log("selector command=just --justfile %q --working-directory %q -- %s cwd=%q timeout=%s",justfile,root,source,root,timeout)
 out,err:=command.Output()
 log("selector exit source=%q err=%v stdoutBytes=%d",source,err,len(out))
 output("selector stdout",out)
 if ctx.Err()!=nil{return nil,fmt.Errorf("selector %s timed out after %s: %w (run the options recipe directly to diagnose)",source,timeout,ctx.Err())}
 if err!=nil{
  if e,ok:=err.(*exec.ExitError);ok{output("selector stderr",e.Stderr);return nil,fmt.Errorf("selector %s failed: %w: %s",source,err,strings.TrimSpace(string(e.Stderr)))}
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
 if len(choices)==0{log("selector=%q parsed no choices; raw stdout=%q",source,string(out));return nil,fmt.Errorf("selector %s returned no choices (run with --debug to inspect stdout)",source)}
 return choices,nil
}
