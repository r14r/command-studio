package main

import (
 "bufio"
 "context"
 "os/signal"
 "github.com/r14r/command-studio/src/ai"
 "github.com/r14r/command-studio/src/application"
 "github.com/r14r/command-studio/src/migration"
 "flag"
 "fmt"
 "os"
 "path/filepath"
 "strings"

 "gopkg.in/yaml.v3"
 config "github.com/r14r/command-studio/src/config"
 "github.com/r14r/command-studio/src/registry"
 syncengine "github.com/r14r/command-studio/src/sync"
)

var studioConfigOverride string

type studioParam = config.Parameter
type studioRecipe = config.Recipe
type studioGroup = config.Group
type studioConfig = config.Config
func ptr[T any](v T)*T{return &v}
func configPath(root,jf string) string {
 if studioConfigOverride=="" {return config.CatalogPath(root)}
 if filepath.IsAbs(studioConfigOverride){return studioConfigOverride}
 return filepath.Join(root,studioConfigOverride)
}
func readStudioConfig(path string)(*studioConfig,error){return config.Read(path)}
func overlayParam(u uiParam,p studioParam)uiParam{return registry.OverlayParam(u,p)}
func overlayRecipe(r recipe,m studioRecipe)recipe{return registry.OverlayRecipe(r,m)}
func applyStudioConfig(rs []recipe,c *studioConfig)[]recipe{return registry.Apply(rs,c)}
func exportParam(p parameter)studioParam{return syncengine.ExportParam(p)}
func exportRecipe(r recipe)studioRecipe{return syncengine.ExportRecipe(r)}
func validVirtual(r recipe,p studioParam)bool{return syncengine.ValidVirtual(r,p)}
func reconcileStudio(c *studioConfig,rs []recipe,prune bool)([]string,[]string){return syncengine.Reconcile(c,rs,prune)}
func validateStudio(c *studioConfig,rs []recipe)[]string{return registry.Validate(c,rs)}
func atomicStudioWrite(path string,data []byte,mode os.FileMode)error{return config.WriteAtomic(path,data,mode)}
func runStudioConfig(command string,args []string)error{
 fs:=newCLIFlags(command)
 root:=fs.String("root",".","project directory");file:=fs.String("justfile","","explicit justfile");fs.alias("f","justfile");fs.alias("file","justfile");fs.alias("r","root");fs.alias("c","config");fs.alias("d","debug")
 fs.StringVar(&studioConfigOverride,"config","","explicit studio configuration")
 useAI:=fs.Bool("ai",false,"enable local AI metadata");noAI:=fs.Bool("no-ai",false,"disable AI metadata");regroup:=fs.Bool("regroup",false,"allow AI to regroup existing recipes");debug:=fs.Bool("debug",false,"trace discovery");dry:=fs.Bool("dry-run",false,"preview without writing")
 interactive:=fs.Bool("interactive",false,"confirm proposed synchronization before writing");prune:=fs.Bool("prune",false,"remove stale entries");strict:=fs.Bool("strict",false,"fail on unresolved issues")
 force:=fs.Bool("force",false,"regenerate Just recipe metadata (retain universal commands)");remove:=fs.Bool("remove-inline",false,"remove migrated annotations");backup:=fs.Bool("backup",false,"back up Justfile before removal")
 if e:=fs.Parse(args);e!=nil{if e==flag.ErrHelp{return nil};return e};if fs.NArg()!=0{return fmt.Errorf("unexpected argument: %s",fs.Arg(0))}
 if *useAI&&*noAI{return fmt.Errorf("--ai and --no-ai conflict")};if *regroup&&*noAI{return fmt.Errorf("--regroup requires AI")};if command=="check"&&(*useAI||*regroup){return fmt.Errorf("AI generation requires migrate or sync")}
 if *prune&&command!="sync"{return fmt.Errorf("--prune requires sync")}
 if (*remove||*backup||*force)&&command!="migrate"{return fmt.Errorf("migration flags require migrate")}
 if *interactive&&command!="sync"{return fmt.Errorf("--interactive requires sync")}
 debugEnabled=*debug
 dir,jf,rs,e:=loadNativeProject(*root,*file);if e!=nil{abs,err:=filepath.Abs(*root);if err!=nil{return err};if *file!=""||!isNoJustfile(abs)||*remove||*backup{return e};dir=abs;jf=filepath.Join(abs,"justfile");rs=nil}
 source,e:=migration.Capture(jf);if e!=nil{return e}
 path:=configPath(dir,jf);if filepath.Clean(path)==filepath.Clean(jf){return fmt.Errorf("configuration cannot be the Justfile")}
 if fi,e:=os.Stat(path);e==nil{if ji,e:=os.Stat(jf);e==nil&&os.SameFile(fi,ji){return fmt.Errorf("configuration cannot refer to the Justfile")}}
 if *remove{if fi,e:=os.Lstat(jf);e!=nil{return e}else if fi.Mode()&os.ModeSymlink!=0{return fmt.Errorf("refusing to remove annotations through a symlink")}}
 sidecar,e:=migration.Capture(path);if e!=nil{return e}
 var c *studioConfig
 if command=="migrate"{c,e=config.ReadLegacy(path)}else{if e=rejectLegacyCatalog(dir,path);e!=nil{return e};c,e=readStudioConfig(path)};if e!=nil{return e}
 if command!="migrate"{if e=rejectLegacySidecars(jf,c);e!=nil{return e}}
 if command=="migrate"&&!*force&&(c==nil||c.Version!=3){
  if c==nil{oldCatalog:=filepath.Join(dir,"wizard.yaml");if _,e=migration.Capture(oldCatalog);e!=nil{return e};c,e=config.ReadLegacy(oldCatalog);if e!=nil{return e}}
  legacy,e:=config.FindLegacy(jf);if e!=nil{return e}
  if legacy!=""{if _,e=migration.Capture(legacy);e!=nil{return e};old,e:=config.ReadLegacy(legacy);if e!=nil{return e};if old==nil{return fmt.Errorf("legacy configuration disappeared")};if c==nil{c=old}else{if e=config.MergeLegacy(c,old);e!=nil{return e}}}
 }
 debugLog("config command=%s path=%q existing=%v",command,path,sidecar.Exists)
 if command=="check"&&c==nil{return fmt.Errorf("missing %s; run migrate",path)}
 
 if c==nil{c=&studioConfig{Groups:map[string]studioGroup{},Recipes:map[string]studioRecipe{}}};if *force{c.Recipes=map[string]studioRecipe{}};previousVersion:=c.Version;c.Version=3
 var accept func(string)bool
 if *interactive&&!*dry{reader:=bufio.NewReader(os.Stdin);accept=func(change string)bool{fmt.Printf("%s [y/N] ",change);answer,e:=reader.ReadString('\n');return e==nil&&strings.EqualFold(strings.TrimSpace(answer),"y")}}
 eligible:=map[string]bool{};for _,r:=range rs{_,exists:=c.Recipes[r.Name];if !exists||*regroup{eligible[r.Name]=true}}
 changes,issues:=syncengine.ReconcileWith(c,rs,*prune&&command!="check",accept)
 if command!="check"&&strings.TrimSpace(c.Studio.Title)==""{title:=filepath.Base(dir);change:="Set studio.title: "+title;if accept==nil||accept(change){c.Studio.Title=title;changes=append(changes,change)}}
 for _,r:=range rs{if m,ok:=c.Recipes[r.Name];!ok||m.Hidden!=nil&&*m.Hidden{delete(eligible,r.Name)}}
 if command!="check"&&!*noAI&&len(eligible)>0{dir,err:=ai.DataDir();if err==nil{settings,se:=ai.Load(dir);if se!=nil{err=se}else if (*useAI||*regroup||settings.Enabled)&&settings.Provider!="rules"{ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt);provider,pe:=ai.Open(ctx,dir,settings);if pe==nil{fmt.Fprintln(os.Stderr,"[AI] Classifying recipes with",settings.Model);assignments,ae:=ai.Classify(ctx,provider,rs,c,eligible);provider.Close();if ctx.Err()!=nil{stop();return ctx.Err()};if ae==nil{changes=append(changes,ai.Apply(c,assignments,accept)...)}else{err=ae}}else{err=pe};if ctx.Err()!=nil{stop();return ctx.Err()};stop()}};if err!=nil{if *useAI||*regroup{return err};fmt.Fprintln(os.Stderr,"[AI] Falling back to rules:",err)}}
 semantic:=validateStudio(c,rs);issues=append(issues,semantic...)
 debugLog("config reconciliation changes=%d issues=%d",len(changes),len(issues))
 for _,s:=range changes{fmt.Println(s)};for _,s:=range issues{fmt.Println("[WARN]",s)}
 if command=="check"{catalog,e:=application.LoadFile(dir,path);if e!=nil{return e};catalog.AddRecipes(applyStudioConfig(rs,c));if e=catalog.PrepareWorkflows();e!=nil{return e};if len(changes)+len(issues)>0{return fmt.Errorf("configuration is not synchronized or invalid")};fmt.Println("[OK]",path);return nil}
 if len(semantic)>0||len(issues)>0&&(*strict||command=="migrate"){return fmt.Errorf("configuration has unresolved issues")}
 if (command=="sync"||command=="migrate"&&!*remove&&!*force&&!*backup)&&len(changes)==0&&!*dry&&sidecar.Exists&&previousVersion==3{if len(issues)>0{fmt.Println("[WARN] No changes written; unresolved issues remain.")}else{fmt.Println("[OK] Already synchronized:",path)};return nil}
 data,e:=yaml.Marshal(c);if e!=nil{return e};if _,e=application.Decode(data);e!=nil{return e}
 var updated []byte
 if *remove{updated,e=migration.Prepare(dir,jf,source,rs);if e!=nil{return e}}
 if *dry{_,e=os.Stdout.Write(data);return e}
 if *interactive&&len(changes)==0&&previousVersion==3{fmt.Println("No changes written.");return nil}
 if command=="migrate"&&sidecar.Exists&&previousVersion!=3{if e=migration.Backup(path,sidecar);e!=nil{return fmt.Errorf("configuration backup: %w",e)}}
 if *remove{
  if e=migration.Commit(jf,path,source,sidecar,updated,data);e!=nil{return e}
 }else{
  if e=source.Verify(jf);e!=nil{return e}
  if *backup{if e=migration.Backup(jf,source);e!=nil{return e}}
  if e=migration.Save(path,sidecar,data);e!=nil{return e}
 }
 fmt.Println("[OK] Saved",path);return nil
}
