package main

import (
 "bufio"
 "flag"
 "fmt"
 "os"
 "path/filepath"
 "sort"
 "strings"
 "strconv"
 "math"

 "gopkg.in/yaml.v3"
 config "github.com/r14r/just-wizard/internal/config"
 "github.com/r14r/just-wizard/internal/registry"
 syncengine "github.com/r14r/just-wizard/internal/sync"
)

var wizardConfigOverride string

type wizardParam = config.Parameter
type wizardRecipe = config.Recipe
type wizardGroup = config.Group
type wizardConfig = config.Config
func ptr[T any](v T)*T{return &v}
func configPath(root,jf string) string {
 if wizardConfigOverride=="" {return jf+".wizard"}
 if filepath.IsAbs(wizardConfigOverride){return wizardConfigOverride}
 return filepath.Join(root,wizardConfigOverride)
}
func readWizardConfig(path string)(*wizardConfig,error){return config.Read(path)}
func overlayParam(u uiParam,p wizardParam)uiParam{return registry.OverlayParam(u,p)}
func overlayRecipe(r recipe,m wizardRecipe)recipe{return registry.OverlayRecipe(r,m)}
func applyWizardConfig(rs []recipe,c *wizardConfig)[]recipe{return registry.Apply(rs,c)}
func exportParam(p parameter)wizardParam{return syncengine.ExportParam(p)}
func exportRecipe(r recipe)wizardRecipe{return syncengine.ExportRecipe(r)}
func validVirtual(r recipe,p wizardParam)bool{return syncengine.ValidVirtual(r,p)}
func reconcileWizard(c *wizardConfig,rs []recipe,prune bool)([]string,[]string){return syncengine.Reconcile(c,rs,prune)}
func validateWizard(c *wizardConfig,rs []recipe)[]string{
 var issues []string;known:=map[string]bool{};for _,r:=range rs{known[r.Name]=true}
 if c.Wizard.Window.Width<0||c.Wizard.Window.Height<0{issues=append(issues,"window dimensions must be non-negative")}
 switch c.Wizard.Theme{case "","system","light","dark":default:issues=append(issues,"unknown wizard theme "+c.Wizard.Theme)}
 for n,g:=range c.Groups{if g.Icon!=""&&!strings.Contains(", "+uiIcons+",",", "+g.Icon+","){issues=append(issues,"group "+n+": unknown icon "+g.Icon)}}
 for p:=range c.Patterns{if _,e:=filepath.Match(p,"");e!=nil{issues=append(issues,"invalid pattern: "+p)}}
 for _,r:=range applyWizardConfig(rs,c){
  if r.Icon!=""&&!strings.Contains(", "+uiIcons+",",", "+r.Icon+","){issues=append(issues,r.Name+": unknown icon "+r.Icon)}
  for _,p:=range r.Params{u:=p.UI;prefix:=r.Name+"."+p.Name+": "
   switch u.Type{case "","text","password","number","path","select","checkbox":default:issues=append(issues,prefix+"unknown type "+u.Type)}
   if u.Source!=""&&(!known[u.Source]||!sourceNamePattern.MatchString(u.Source)||u.Source==r.Name||len(u.Options)>0){issues=append(issues,prefix+"invalid source "+u.Source)}
   for _,b:=range []string{u.Min,u.Max}{if b!=""{v,e:=strconv.ParseFloat(b,64);if e!=nil||math.IsNaN(v)||math.IsInf(v,0){issues=append(issues,prefix+"invalid bound "+b)}}}
   if u.Min!=""&&u.Max!=""{a,_:=strconv.ParseFloat(u.Min,64);b,_:=strconv.ParseFloat(u.Max,64);if a>b{issues=append(issues,prefix+"min exceeds max")}}
   if u.HasDefault{if e:=p.Validate(u.Default);e!=nil{issues=append(issues,prefix+e.Error())}}
  }
 }
 sort.Strings(issues);return issues
}
func atomicWizardWrite(path string,data []byte,mode os.FileMode)error{return config.WriteAtomic(path,data,mode)}
func runWizardConfig(command string,args []string)error{
 fs:=flag.NewFlagSet(command,flag.ContinueOnError)
 root:=fs.String("root",".","project directory");file:=fs.String("justfile","","explicit justfile");fs.StringVar(file,"f","","alias for --justfile")
 fs.StringVar(&wizardConfigOverride,"config","","explicit wizard configuration")
 debug:=fs.Bool("debug",false,"trace discovery");dry:=fs.Bool("dry-run",false,"preview without writing")
 interactive:=fs.Bool("interactive",false,"confirm proposed synchronization before writing");prune:=fs.Bool("prune",false,"remove stale entries");strict:=fs.Bool("strict",false,"fail on unresolved issues")
 force:=fs.Bool("force",false,"replace existing wizard configuration");remove:=fs.Bool("remove-inline",false,"remove migrated annotations");backup:=fs.Bool("backup",false,"back up Justfile before removal")
 if e:=fs.Parse(args);e!=nil{if e==flag.ErrHelp{return nil};return e};if fs.NArg()!=0{return fmt.Errorf("unexpected argument: %s",fs.Arg(0))}
 if (*remove||*backup||*force)&&command!="migrate"{return fmt.Errorf("migration flags require migrate")}
 if *interactive&&command!="sync"{return fmt.Errorf("--interactive requires sync")}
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
 if command=="sync"&&len(changes)==0&&len(issues)==0{if _,e:=os.Stat(path);e==nil{fmt.Println("[OK] Already synchronized:",path);return nil}}
 data,e:=yaml.Marshal(c);if e!=nil{return e}
 if *dry{_,e=os.Stdout.Write(data);return e}
 if *interactive{fmt.Print("Apply synchronization changes? [y/N] ");answer,e:=bufio.NewReader(os.Stdin).ReadString('\n');if e!=nil||!strings.EqualFold(strings.TrimSpace(answer),"y"){fmt.Println("No changes written.");return nil}}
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
