package main

import (
 "fmt"
 "io"
 "strconv"
 "strings"
 "text/tabwriter"
 "github.com/r14r/command-studio/src/application"
)

type cliValues map[string]string
func(v *cliValues)String()string{return ""}
func(v *cliValues)Set(raw string)error{
 key,value,ok:=strings.Cut(raw,"=");if !ok||key==""{return fmt.Errorf("parameter must be name=value")}
 if *v==nil{*v=cliValues{}};if _,exists:=(*v)[key];exists{return fmt.Errorf("duplicate parameter %s",key)};(*v)[key]=value;return nil
}
type cliTarget struct{id,slug,description string;workflow bool}
func targets(c *application.Catalog)[]cliTarget{
 out:=[]cliTarget{};for _,cmd:=range c.List(){desc:=cmd.Description;if desc==""{desc=cmd.Label};out=append(out,cliTarget{id:cmd.ID,slug:cmd.ID,description:desc})}
 for _,wf:=range c.WorkflowList(){desc:=wf.Description;if desc==""{desc=wf.Label};out=append(out,cliTarget{id:wf.ID,slug:"workflow:"+wf.ID,description:desc,workflow:true})};return out
}
func validateTargetFilter(filter string)error{
 switch filter{case "", "command", "workflow":return nil;default:return fmt.Errorf("invalid --filter %q; expected command or workflow",filter)}
}
func printTargets(w io.Writer,c *application.Catalog,filter string)error{
 if e:=validateTargetFilter(filter);e!=nil{return e}
 tw:=tabwriter.NewWriter(w,0,4,2,' ',0);fmt.Fprintln(tw,"NR\tTYPE\tCOMMAND / WORKFLOW\tDESCRIPTION")
 for i,t:=range targets(c){kind:="command";if t.workflow{kind="workflow"};if filter!=""&&filter!=kind{continue};fmt.Fprintf(tw,"%d\t%s\t%s\t%s\n",i+1,kind,t.slug,strings.Join(strings.Fields(t.description)," "))};return tw.Flush()
}
func resolveTarget(c *application.Catalog,query string)(cliTarget,error){
 all:=targets(c);if n,e:=strconv.Atoi(query);e==nil{if n<1||n>len(all){return cliTarget{},fmt.Errorf("unknown command number %d; use --list",n)};return all[n-1],nil}
 // Exact qualified identifiers take priority; bare names must be unique.
 for _,t:=range all{if strings.Contains(query,":")&&t.slug==query{return t,nil}}
 var matches []cliTarget;for _,t:=range all{if t.id==query||strings.TrimPrefix(t.slug,"just:")==query{matches=append(matches,t)}}
 if len(matches)==1{return matches[0],nil};if len(matches)>1{return cliTarget{},fmt.Errorf("ambiguous command %q; use a qualified slug from --list",query)}
 return cliTarget{},fmt.Errorf("unknown command %q; use --list",query)
}
