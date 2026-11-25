package main

import (
 "bufio"
 "github.com/r14r/just-wizard/internal/migration"
 "flag"
 "fmt"
 "os"
 "path/filepath"
 "strings"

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
 if wizardConfigOverride=="" {return config.ExistingPath(jf)}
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
func validateWizard(c *wizardConfig,rs []recipe)[]string{return registry.Validate(c,rs)}
func atomicWizardWrite(path string,data []byte,mode os.FileMode)error{return config.WriteAtomic(path,data,mode)}
func runWizardConfig(command string,args []string)error{
 fs:=flag.NewFlagSet(command,flag.ContinueOnError)
 root:=fs.String("root",".","project directory");file:=fs.String("justfile","","explicit justfile");fs.StringVar(file,"f","","alias for --justfile")
 fs.StringVar(&wizardConfigOverride,"config","","explicit wizard configuration")
 debug:=fs.Bool("debug",false,"trace discovery");dry:=fs.Bool("dry-run",false,"preview without writing")
 interactive:=fs.Bool("interactive",false,"confirm proposed synchronization before writing");prune:=fs.Bool("prune",false,"remove stale entries");strict:=fs.Bool("strict",false,"fail on unresolved issues")
 force:=fs.Bool("force",false,"replace existing wizard configuration");remove:=fs.Bool("remove-inline",false,"remove migrated annotations");backup:=fs.Bool("backup",false,"back up Justfile before removal")
 if e:=fs.Parse(args);e!=nil{if e==flag.ErrHelp{return nil};return e};if fs.NArg()!=0{return fmt.Errorf("unexpected argument: %s",fs.Arg(0))}
 if *prune&&command!="sync"{return fmt.Errorf("--prune requires sync")}
 if (*remove||*backup||*force)&&command!="migrate"{return fmt.Errorf("migration flags require migrate")}
 if *interactive&&command!="sync"{return fmt.Errorf("--interactive requires sync")}
 debugEnabled=*debug
 dir,jf,rs,e:=loadNativeProject(*root,*file);if e!=nil{return e}
 source,e:=migration.Capture(jf);if e!=nil{return e}
 path:=configPath(dir,jf);if command=="migrate"&&wizardConfigOverride==""&&path==jf+".wizard"{path=config.DefaultPath(jf)};if filepath.Clean(path)==filepath.Clean(jf){return fmt.Errorf("configuration cannot be the Justfile")}
 if fi,e:=os.Stat(path);e==nil{if ji,e:=os.Stat(jf);e==nil&&os.SameFile(fi,ji){return fmt.Errorf("configuration cannot refer to the Justfile")}}
 if *remove{if fi,e:=os.Lstat(jf);e!=nil{return e}else if fi.Mode()&os.ModeSymlink!=0{return fmt.Errorf("refusing to remove annotations through a symlink")}}
 sidecar,e:=migration.Capture(path);if e!=nil{return e}
 c,e:=readWizardConfig(path);if e!=nil{return e}
 if command=="migrate"&&c==nil&&wizardConfigOverride==""&&path!=jf+".wizard"&&!*force{c,e=readWizardConfig(jf+".wizard");if e!=nil{return e}}
 debugLog("config command=%s path=%q existing=%v",command,path,sidecar.Exists)
 if command=="check"&&c==nil{return fmt.Errorf("missing %s; run migrate",path)}
 if command=="migrate"&&sidecar.Exists&&!*force{return fmt.Errorf("%s exists; use sync or --force",path)}
 if c==nil||*force{c=&wizardConfig{Version:1,Groups:map[string]wizardGroup{},Recipes:map[string]wizardRecipe{}}}
 var accept func(string)bool
 if *interactive&&!*dry{reader:=bufio.NewReader(os.Stdin);accept=func(change string)bool{fmt.Printf("%s [y/N] ",change);answer,e:=reader.ReadString('\n');return e==nil&&strings.EqualFold(strings.TrimSpace(answer),"y")}}
 changes,issues:=syncengine.ReconcileWith(c,rs,*prune&&command!="check",accept)
 semantic:=validateWizard(c,rs);issues=append(issues,semantic...)
 debugLog("config reconciliation changes=%d issues=%d",len(changes),len(issues))
 for _,s:=range changes{fmt.Println(s)};for _,s:=range issues{fmt.Println("[WARN]",s)}
 if command=="check"{if len(changes)+len(issues)>0{return fmt.Errorf("configuration is not synchronized or invalid")};fmt.Println("[OK]",path);return nil}
 if len(semantic)>0||len(issues)>0&&(*strict||command=="migrate"){return fmt.Errorf("configuration has unresolved issues")}
 if command=="sync"&&len(changes)==0&&!*dry&&sidecar.Exists{if len(issues)>0{fmt.Println("[WARN] No changes written; unresolved issues remain.")}else{fmt.Println("[OK] Already synchronized:",path)};return nil}
 data,e:=yaml.Marshal(c);if e!=nil{return e}
 var updated []byte
 if *remove{updated,e=migration.Prepare(dir,jf,source,rs);if e!=nil{return e}}
 if *dry{_,e=os.Stdout.Write(data);return e}
 if *interactive&&len(changes)==0{fmt.Println("No changes written.");return nil}
 if *remove{
  if e=migration.Commit(jf,path,source,sidecar,updated,data);e!=nil{return e}
 }else{
  if e=source.Verify(jf);e!=nil{return e}
  if *backup{if e=migration.Backup(jf,source);e!=nil{return e}}
  if e=migration.Save(path,sidecar,data);e!=nil{return e}
 }
 fmt.Println("[OK] Saved",path);return nil
}
