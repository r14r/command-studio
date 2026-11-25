package main

import (
 "bufio"
 "bytes"
 "context"
 "os/exec"
 "time"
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
 if (*remove||*backup||*force)&&command!="migrate"{return fmt.Errorf("migration flags require migrate")}
 if *interactive&&command!="sync"{return fmt.Errorf("--interactive requires sync")}
 debugEnabled=*debug
 dir,jf,rs,e:=loadNativeProject(*root,*file);if e!=nil{return e}
 path:=configPath(dir,jf);if filepath.Clean(path)==filepath.Clean(jf){return fmt.Errorf("configuration cannot be the Justfile")}
 if fi,e:=os.Stat(path);e==nil{if ji,e:=os.Stat(jf);e==nil&&os.SameFile(fi,ji){return fmt.Errorf("configuration cannot refer to the Justfile")}}
 if *remove{if fi,e:=os.Lstat(jf);e!=nil{return e}else if fi.Mode()&os.ModeSymlink!=0{return fmt.Errorf("refusing to remove annotations through a symlink")}}
 c,e:=readWizardConfig(path);if e!=nil{return e}
 if command=="check"&&c==nil{return fmt.Errorf("missing %s; run migrate",path)}
 if command=="migrate"&&c!=nil&&!*force{return fmt.Errorf("%s exists; use sync or --force",path)}
 if c==nil||*force{c=&wizardConfig{Version:1,Groups:map[string]wizardGroup{},Recipes:map[string]wizardRecipe{}}}
 var accept func(string)bool
 if *interactive&&!*dry{reader:=bufio.NewReader(os.Stdin);accept=func(change string)bool{fmt.Printf("%s [y/N] ",change);answer,e:=reader.ReadString('\n');return e==nil&&strings.EqualFold(strings.TrimSpace(answer),"y")}}
 changes,issues:=syncengine.ReconcileWith(c,rs,*prune&&command!="check",accept)
 issues=append(issues,validateWizard(c,rs)...)
 for _,s:=range changes{fmt.Println(s)};for _,s:=range issues{fmt.Println("[WARN]",s)}
 if command=="check"{if len(changes)+len(issues)>0{return fmt.Errorf("configuration is not synchronized or invalid")};fmt.Println("[OK]",path);return nil}
 if len(issues)>0&&(*strict||command=="migrate"){return fmt.Errorf("configuration has unresolved issues")}
 if command=="sync"&&len(changes)==0&&!*dry{if _,e:=os.Stat(path);e==nil{fmt.Println("[OK] Already synchronized:",path);return nil}}
 data,e:=yaml.Marshal(c);if e!=nil{return e}
 if *dry{_,e=os.Stdout.Write(data);return e}
 if *interactive&&len(changes)==0{fmt.Println("No changes written.");return nil}
 if *remove{
  old,e:=os.ReadFile(jf);if e!=nil{return e}
  updated,e:=migration.Strip(old,rs);if e!=nil{return e}
  tmp,e:=os.CreateTemp(filepath.Dir(jf),".wizard-validate-*");if e!=nil{return e};defer os.Remove(tmp.Name())
  _,e=tmp.Write(updated);ce:=tmp.Close();if e!=nil{return e};if ce!=nil{return ce}
  ctx,cancel:=context.WithTimeout(context.Background(),15*time.Second);defer cancel()
  cmd:=exec.CommandContext(ctx,"just","--justfile",tmp.Name(),"--working-directory",dir,"--dump","--dump-format","json");cmd.Dir=dir
  if out,e:=cmd.CombinedOutput();e!=nil{return fmt.Errorf("proposed Justfile rejected: %w: %s",e,out)}
  current,e:=os.ReadFile(jf);if e!=nil{return e};if !bytes.Equal(current,old){return fmt.Errorf("Justfile changed during migration")}
  info,e:=os.Stat(jf);if e!=nil{return e}
  if *backup||*remove{f,e:=os.OpenFile(jf+".bak",os.O_WRONLY|os.O_CREATE|os.O_EXCL,info.Mode().Perm());if e!=nil{return e};_,e=f.Write(old);ce:=f.Close();if e!=nil{return e};if ce!=nil{return ce}}
  if e=atomicWizardWrite(path,data,0644);e!=nil{return e}
  if e=atomicWizardWrite(jf,updated,info.Mode());e!=nil{return e}
 }else{if *backup{old,e:=os.ReadFile(jf);if e!=nil{return e};f,e:=os.OpenFile(jf+".bak",os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{return e};_,e=f.Write(old);ce:=f.Close();if e!=nil{return e};if ce!=nil{return ce}};if e=atomicWizardWrite(path,data,0644);e!=nil{return e}}
 fmt.Println("[OK] Saved",path);return nil
}
