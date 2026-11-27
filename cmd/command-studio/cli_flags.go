package main

import (
 "flag"
 "fmt"
 "io"
 "os"
 "strings"
 "sort"
)
type cliFlags struct{*flag.FlagSet; aliases map[string]string}
func newCLIFlags(name string)*cliFlags{
 f:=&cliFlags{flag.NewFlagSet(name,flag.ContinueOnError),map[string]string{}}
 f.SetOutput(os.Stdout)
 f.Usage=func(){f.printHelp(f.Output())}
 return f
}
func(f *cliFlags)alias(short,long string){f.aliases[short]=long}
func(f *cliFlags)printHelp(w io.Writer){
 fmt.Fprintf(w,"Usage: command-studio %s [options]\n\nOptions:\n",f.Name())
 var names []string;f.VisitAll(func(v *flag.Flag){if _,ok:=f.aliases[v.Name];!ok{names=append(names,v.Name)}})
 sort.Strings(names)
 for _,n:=range names{v:=f.Lookup(n);label:="--"+n;var aliases []string;for a,target:=range f.aliases{if target==n{prefix:="--";if len(a)==1{prefix="-"};aliases=append(aliases,prefix+a)}};sort.Slice(aliases,func(i,j int)bool{if len(aliases[i])==2&&len(aliases[j])!=2{return true};if len(aliases[j])==2&&len(aliases[i])!=2{return false};return aliases[i]<aliases[j]});if len(aliases)>0{label=strings.Join(aliases,", ")+", "+label}
  if b,ok:=v.Value.(interface{IsBoolFlag()bool});!ok||!b.IsBoolFlag(){label+=" "+flagType(v)}
  fmt.Fprintf(w,"  %-31s %s",label,v.Usage);if v.DefValue!=""&&v.DefValue!="false"&&v.DefValue!="0"{fmt.Fprintf(w," (default %s)",v.DefValue)};fmt.Fprintln(w)
 }
 fmt.Fprintln(w,"  -h, --help                      Show help")
}
func flagType(v *flag.Flag)string{if g,ok:=v.Value.(flag.Getter);ok{switch g.Get().(type){case int:return "int";case bool:return "bool"}};return "string"}
func(f *cliFlags)Parse(args []string)error{
 normalized:=make([]string,0,len(args))
 for i:=0;i<len(args);i++{arg:=args[i]
  if arg=="--"{normalized=append(normalized,args[i:]...);break}
  if arg=="help"||arg=="-h"||arg=="--help"{f.printHelp(f.Output());return flag.ErrHelp}
  if !strings.HasPrefix(arg,"-")||arg=="-"{normalized=append(normalized,args[i:]...);break}
  long:=strings.HasPrefix(arg,"--");name:=strings.TrimPrefix(arg,"-");if long{name=strings.TrimPrefix(name,"-")}
  name,value,has:=strings.Cut(name,"=")
  if (long&&len(name)<2)||(!long&&len(name)!=1){return fmt.Errorf("invalid option syntax %q; use -x or --name",arg)}
  if target,ok:=f.aliases[name];ok{name=target}
  v:=f.Lookup(name);if v==nil{return fmt.Errorf("unknown option %q",arg)}
  if has{normalized=append(normalized,"--"+name+"="+value);continue}
  normalized=append(normalized,"--"+name)
  if b,ok:=v.Value.(interface{IsBoolFlag()bool});ok&&b.IsBoolFlag(){continue}
  if i+1>=len(args)||strings.HasPrefix(args[i+1],"--"){return fmt.Errorf("option %s requires a value",arg)}
  i++;normalized=append(normalized,args[i])
 }
 return f.FlagSet.Parse(normalized)
}
