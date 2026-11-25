package main

import (
 "bytes"
 "flag"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "sort"
 "strings"
 "strconv"
 "math"

 "gopkg.in/yaml.v3"
)

var wizardConfigOverride string

type wizardParam struct {
 Type *string `yaml:"type,omitempty"`
 Label *string `yaml:"label,omitempty"`
 Description *string `yaml:"description,omitempty"`
 Default *string `yaml:"default,omitempty"`
 Min *string `yaml:"min,omitempty"`
 Max *string `yaml:"max,omitempty"`
 Source *string `yaml:"source,omitempty"`
 Flag *string `yaml:"flag,omitempty"`
 Required *bool `yaml:"required,omitempty"`
 Options *[]string `yaml:"options,omitempty"`
}
type wizardRecipe struct {
 Group *string `yaml:"group,omitempty"`
 Label *string `yaml:"label,omitempty"`
 Description *string `yaml:"description,omitempty"`
 Icon *string `yaml:"icon,omitempty"`
 Confirm *bool `yaml:"confirm,omitempty"`
 Hidden *bool `yaml:"hidden,omitempty"`
 Parameters map[string]wizardParam `yaml:"parameters,omitempty"`
}
type wizardGroup struct {
 Icon string `yaml:"icon,omitempty"`
 Order int `yaml:"order,omitempty"`
}
type wizardConfig struct {
 Version int `yaml:"version"`
 Wizard map[string]any `yaml:"wizard,omitempty"`
 Groups map[string]wizardGroup `yaml:"groups,omitempty"`
 Defaults wizardRecipe `yaml:"defaults,omitempty"`
 Patterns map[string]wizardRecipe `yaml:"patterns,omitempty"`
 Recipes map[string]wizardRecipe `yaml:"recipes"`
}
func ptr[T any](v T)*T{return &v}
func configPath(root,jf string) string {
 if wizardConfigOverride=="" {return jf+".wizard"}
 if filepath.IsAbs(wizardConfigOverride){return wizardConfigOverride}
 return filepath.Join(root,wizardConfigOverride)
}
func readWizardConfig(path string)(*wizardConfig,error){
 b,e:=os.ReadFile(path);if os.IsNotExist(e){return nil,nil};if e!=nil{return nil,e}
 d:=yaml.NewDecoder(bytes.NewReader(b));d.KnownFields(true)
 var c wizardConfig
 if e=d.Decode(&c);e!=nil{return nil,fmt.Errorf("%s: %w",path,e)}
 var extra any
 if e=d.Decode(&extra);e!=io.EOF{return nil,fmt.Errorf("%s: expected one YAML document",path)}
 if c.Version!=1{return nil,fmt.Errorf("%s: unsupported wizard version %d",path,c.Version)}
 if c.Recipes==nil{c.Recipes=map[string]wizardRecipe{}}
 if c.Groups==nil{c.Groups=map[string]wizardGroup{}}
 return &c,nil
}
func overlayParam(u uiParam,p wizardParam)uiParam{
 for _,v:=range []struct{dst *string;src *string}{{&u.Type,p.Type},{&u.Label,p.Label},{&u.Description,p.Description},{&u.Min,p.Min},{&u.Max,p.Max},{&u.Source,p.Source},{&u.FlagName,p.Flag}}{if v.src!=nil{*v.dst=*v.src}}
 if p.Default!=nil{u.Default=*p.Default;u.HasDefault=true}
 if p.Required!=nil{u.Required=*p.Required}
 if p.Options!=nil{u.Options=append([]string(nil),(*p.Options)...)}
 // An explicitly selected source or static list replaces its inherited counterpart.
 if p.Source!=nil&&*p.Source!=""&&p.Options==nil{u.Options=nil}
 if p.Options!=nil&&p.Source==nil{u.Source=""}
 return u
}
func overlayRecipe(r recipe,m wizardRecipe)recipe{
 for _,v:=range []struct{dst *string;src *string}{{&r.Group,m.Group},{&r.Label,m.Label},{&r.Description,m.Description},{&r.Icon,m.Icon}}{if v.src!=nil{*v.dst=*v.src}}
 if m.Confirm!=nil{r.Confirm=*m.Confirm};if m.Hidden!=nil{r.Hidden=*m.Hidden}
 r.Params=append([]parameter(nil),r.Params...)
 existing:=map[string]bool{};star:=false
 for i:=range r.Params{p:=&r.Params[i];existing[p.Name]=true;star=star||p.Kind=="star";p.UI=overlayParam(p.UI,m.Parameters[p.Name])}
 if star{names:=[]string{};for n:=range m.Parameters{if !existing[n]{names=append(names,n)}};sort.Strings(names)
 for _,n:=range names{u:=overlayParam(uiParam{},m.Parameters[n]);if validUIFlag.MatchString(u.FlagName){r.Params=append(r.Params,parameter{Name:n,UI:u,UIOnly:true})}}}
 return r
}
func applyWizardConfig(rs []recipe,c *wizardConfig)[]recipe{
 out:=make([]recipe,0,len(rs));seen:=map[string]bool{};patterns:=[]string{}
 for pattern:=range c.Patterns{patterns=append(patterns,pattern)};sort.Strings(patterns)
 for _,r:=range rs{
  r=overlayRecipe(r,c.Defaults)
  for _,pattern:=range patterns{if ok,_:=filepath.Match(pattern,r.Name);ok{r=overlayRecipe(r,c.Patterns[pattern])}}
  r=overlayRecipe(r,c.Recipes[r.Name])
  key:=r.Name+"\x00"+r.Group;if !seen[key]{seen[key]=true;out=append(out,r)}
 }
 return out
}
func exportParam(p parameter)wizardParam{
 u:=p.UI;m:=wizardParam{}
 for _,v:=range []struct{dst **string;src string}{{&m.Type,u.Type},{&m.Label,u.Label},{&m.Description,u.Description},{&m.Min,u.Min},{&m.Max,u.Max},{&m.Source,u.Source},{&m.Flag,u.FlagName}}{if v.src!=""{*v.dst=ptr(v.src)}}
 if m.Type==nil{m.Type=ptr(inferredType(p))}
 if u.HasDefault{m.Default=ptr(u.Default)};if u.Required{m.Required=ptr(true)}
 if len(u.Options)>0{m.Options=ptr(append([]string(nil),u.Options...))}
 return m
}
func exportRecipe(r recipe)wizardRecipe{
 g:=r.Group;if g==""||g=="Ungrouped"{g=inferredGroup(r.Name)};r.Group=g
 m:=wizardRecipe{Group:ptr(g),Icon:ptr(r.iconID()),Parameters:map[string]wizardParam{}}
 if r.Label!=""{m.Label=ptr(r.Label)}
 if r.Description!=""&&!strings.Contains(r.Description,"@ui "){m.Description=ptr(r.Description)}
 if r.Confirm||risk(r.Name)!=""{m.Confirm=ptr(true)}
 if strings.HasPrefix(r.Name,"options-")||strings.HasPrefix(r.Name,"parameter-"){m.Hidden=ptr(true)}
 for _,p:=range r.Params{m.Parameters[p.Name]=exportParam(p)}
 return m
}
func validVirtual(r recipe,p wizardParam)bool{
 if p.Flag==nil||!validUIFlag.MatchString(*p.Flag){return false}
 for _,v:=range r.Params{if v.Kind=="star"{return true}};return false
}
func reconcileWizard(c *wizardConfig,rs []recipe,prune bool)(changes,issues []string){
 native:=map[string]recipe{};for _,r:=range rs{if _,ok:=native[r.Name];!ok{native[r.Name]=r}}
 names:=[]string{};for n:=range native{names=append(names,n)};sort.Strings(names)
 for _,n:=range names{r:=native[n];m,ok:=c.Recipes[n]
 if !ok{m=exportRecipe(r);changes=append(changes,"[ADD] recipe: "+n)}else{
  if m.Parameters==nil{m.Parameters=map[string]wizardParam{}}
  params:=map[string]bool{}
  for _,p:=range r.Params{params[p.Name]=true;if _,ok:=m.Parameters[p.Name];!ok{m.Parameters[p.Name]=exportParam(p);changes=append(changes,"[ADD] parameter: "+n+"."+p.Name)}}
  for p,v:=range m.Parameters{if !params[p]&&!validVirtual(r,v){if prune{delete(m.Parameters,p);changes=append(changes,"[REMOVE] parameter: "+n+"."+p)}else{issues=append(issues,"stale parameter: "+n+"."+p)}}}
 }
 c.Recipes[n]=m
 if m.Group!=nil{g:=*m.Group;if _,ok:=c.Groups[g];!ok{c.Groups[g]=wizardGroup{};changes=append(changes,"[ADD] group: "+g)}}
 }
 for n:=range c.Recipes{if _,ok:=native[n];!ok{if prune{delete(c.Recipes,n);changes=append(changes,"[REMOVE] recipe: "+n)}else{issues=append(issues,"stale recipe: "+n)}}}
 sort.Strings(changes);sort.Strings(issues);return
}
func validateWizard(c *wizardConfig,rs []recipe)[]string{
 var issues []string;known:=map[string]bool{};for _,r:=range rs{known[r.Name]=true}
 for p:=range c.Patterns{if _,e:=filepath.Match(p,"");e!=nil{issues=append(issues,"invalid pattern: "+p)}}
 for _,r:=range applyWizardConfig(rs,c){
  if r.Icon!=""&&!strings.Contains(", "+uiIcons+",",", "+r.Icon+","){issues=append(issues,r.Name+": unknown icon "+r.Icon)}
  for _,p:=range r.Params{u:=p.UI;prefix:=r.Name+"."+p.Name+": "
   switch u.Type{case "","text","password","number","path","select","checkbox":default:issues=append(issues,prefix+"unknown type "+u.Type)}
   if u.Source!=""&&(!known[u.Source]||!sourceNamePattern.MatchString(u.Source)||u.Source==r.Name||len(u.Options)>0){issues=append(issues,prefix+"invalid source "+u.Source)}
   for _,b:=range []string{u.Min,u.Max}{if b!=""{v,e:=strconv.ParseFloat(b,64);if e!=nil||math.IsNaN(v)||math.IsInf(v,0){issues=append(issues,prefix+"invalid bound "+b)}}}
   if u.Min!=""&&u.Max!=""{a,_:=strconv.ParseFloat(u.Min,64);b,_:=strconv.ParseFloat(u.Max,64);if a>b{issues=append(issues,prefix+"min exceeds max")}}
   if u.HasDefault{if e:=p.validate(u.Default);e!=nil{issues=append(issues,prefix+e.Error())}}
  }
 }
 sort.Strings(issues);return issues
}
func atomicWizardWrite(path string,data []byte,mode os.FileMode)error{
 f,e:=os.CreateTemp(filepath.Dir(path),".wizard-*");if e!=nil{return e};defer os.Remove(f.Name())
 if e=f.Chmod(mode.Perm());e==nil{_,e=f.Write(data)};ce:=f.Close();if e!=nil{return e};if ce!=nil{return ce};return os.Rename(f.Name(),path)
}
func runWizardConfig(command string,args []string)error{
 fs:=flag.NewFlagSet(command,flag.ContinueOnError)
 root:=fs.String("root",".","project directory");file:=fs.String("justfile","","explicit justfile");fs.StringVar(file,"f","","alias for --justfile")
 fs.StringVar(&wizardConfigOverride,"config","","explicit wizard configuration")
 debug:=fs.Bool("debug",false,"trace discovery");dry:=fs.Bool("dry-run",false,"preview without writing")
 prune:=fs.Bool("prune",false,"remove stale entries");strict:=fs.Bool("strict",false,"fail on unresolved issues")
 force:=fs.Bool("force",false,"replace existing wizard configuration");remove:=fs.Bool("remove-inline",false,"remove migrated annotations");backup:=fs.Bool("backup",false,"back up Justfile before removal")
 if e:=fs.Parse(args);e!=nil{if e==flag.ErrHelp{return nil};return e};if fs.NArg()!=0{return fmt.Errorf("unexpected argument: %s",fs.Arg(0))}
 if (*remove||*backup||*force)&&command!="migrate"{return fmt.Errorf("migration flags require migrate")}
 debugEnabled=*debug
 dir,jf,rs,e:=loadNativeProject(*root,*file);if e!=nil{return e}
 path:=configPath(dir,jf);if filepath.Clean(path)==filepath.Clean(jf){return fmt.Errorf("configuration cannot be the Justfile")}
 c,e:=readWizardConfig(path);if e!=nil{return e}
 if command=="check"&&c==nil{return fmt.Errorf("missing %s; run migrate",path)}
 if command=="migrate"&&c!=nil&&!*force{return fmt.Errorf("%s exists; use sync or --force",path)}
 if c==nil||*force{c=&wizardConfig{Version:1,Groups:map[string]wizardGroup{},Recipes:map[string]wizardRecipe{}}}
 changes,issues:=reconcileWizard(c,rs,*prune&&command!="check")
 issues=append(issues,validateWizard(c,rs)...)
 for _,s:=range changes{fmt.Println(s)};for _,s:=range issues{fmt.Println("[WARN]",s)}
 if command=="check"{if len(changes)+len(issues)>0{return fmt.Errorf("configuration is not synchronized or invalid")};fmt.Println("[OK]",path);return nil}
 if len(issues)>0&&(*strict||command=="migrate"){return fmt.Errorf("configuration has unresolved issues")}
 data,e:=yaml.Marshal(c);if e!=nil{return e}
 if *dry{_,e=os.Stdout.Write(data);return e}
 if *remove{
  // Refuse removal if the legacy parser cannot associate an annotation with a recipe.
  old,e:=os.ReadFile(jf);if e!=nil{return e};lines:=strings.Split(string(old),"\n");src:=sourceRecipes(lines);allowed:=map[int]bool{}
  for _,s:=range src{for i:=s.start;i<len(lines)&&(strings.HasPrefix(lines[i],"#")||strings.HasPrefix(lines[i],"["));i++{if strings.HasPrefix(lines[i],"# @ui "){allowed[i]=true}}}
  var kept []string;for i,line:=range lines{if strings.HasPrefix(line,"# @ui ")&&!allowed[i]{return fmt.Errorf("unassociated annotation on line %d",i+1)};if !allowed[i]{kept=append(kept,line)}}
  info,e:=os.Stat(jf);if e!=nil{return e}
  if *backup||*remove{f,e:=os.OpenFile(jf+".bak",os.O_WRONLY|os.O_CREATE|os.O_EXCL,info.Mode().Perm());if e!=nil{return e};_,e=f.Write(old);ce:=f.Close();if e!=nil{return e};if ce!=nil{return ce}}
  if e=atomicWizardWrite(path,data,0644);e!=nil{return e}
  if e=atomicWizardWrite(jf,[]byte(strings.Join(kept,"\n")),info.Mode());e!=nil{return e}
 }else{if *backup{old,e:=os.ReadFile(jf);if e!=nil{return e};f,e:=os.OpenFile(jf+".bak",os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{return e};_,e=f.Write(old);ce:=f.Close();if e!=nil{return e};if ce!=nil{return ce}};if e=atomicWizardWrite(path,data,0644);e!=nil{return e}}
 fmt.Println("[OK] Saved",path);return nil
}
