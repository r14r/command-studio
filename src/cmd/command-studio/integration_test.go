package main
import("os";"os/exec";"path/filepath";"strings";"testing";"github.com/r14r/command-studio/src/config")
func requireJust(t *testing.T){t.Helper();if _,e:=exec.LookPath("just");e!=nil{if os.Getenv("STUDIO_REQUIRE_JUST")=="1"{t.Fatal(e)};t.Skip("just executable unavailable")}}
func TestIntegrationMigrationSyncCheck(t *testing.T){
 requireJust(t);dir:=t.TempDir();jf:=filepath.Join(dir,"justfile")
 old:=[]byte("# @ui group Development\n# @ui label Run tests\n# @ui param suite type=select options=all|unit default=all\n# Native comment\ntest suite=\"all\":\n    @echo \"{{suite}}\"\n")
 if e:=os.WriteFile(jf,old,0600);e!=nil{t.Fatal(e)}
 run:=func(command string,extra ...string)error{return runStudioConfig(command,append([]string{"--root",dir,"--no-ai"},extra...))}
 if e:=run("migrate","--remove-inline","--dry-run");e!=nil{t.Fatal(e)}
 if _,e:=os.Stat(config.DefaultPath(jf));!os.IsNotExist(e){t.Fatal("dry-run wrote config")}
 if e:=run("migrate","--remove-inline");e!=nil{t.Fatal(e)}
 got,e:=os.ReadFile(jf);if e!=nil||strings.Contains(string(got),"# @ui")||!strings.Contains(string(got),"# Native comment"){t.Fatalf("%q %v",got,e)}
 backup,e:=os.ReadFile(jf+".bak");if e!=nil||string(backup)!=string(old){t.Fatal("backup missing or changed")}
 if e:=run("check");e!=nil{t.Fatal(e)}
 before,e:=os.ReadFile(config.DefaultPath(jf));if e!=nil{t.Fatal(e)}
 if e:=run("sync");e!=nil{t.Fatal(e)}
 after,e:=os.ReadFile(config.DefaultPath(jf));if e!=nil||string(before)!=string(after){t.Fatal("no-op sync rewrote config")}
 if e:=os.WriteFile(jf,append(got,[]byte("\nbuild target=\"linux\":\n    @echo \"{{target}}\"\n")...),0600);e!=nil{t.Fatal(e)}
 if e:=run("check");e==nil{t.Fatal("missing recipe not detected")}
 if e:=run("sync");e!=nil{t.Fatal(e)}
 if e:=run("check");e!=nil{t.Fatal(e)}
 cfg,e:=config.Read(config.DefaultPath(jf));if e!=nil||cfg.Recipes["test"].Label==nil||*cfg.Recipes["test"].Label!="Run tests"{t.Fatal("custom metadata lost")}
 if e:=os.WriteFile(jf,got,0600);e!=nil{t.Fatal(e)}
 if e:=run("sync","--prune");e!=nil{t.Fatal(e)}
 if e:=run("check");e!=nil{t.Fatal(e)}
}
func TestIntegrationExamples(t *testing.T){
 requireJust(t);root,e:=filepath.Abs("../../..");if e!=nil{t.Fatal(e)}
 for _,p:=range []string{".","examples","examples/basic","examples/dynamic","examples/modules","examples/parameter","examples/workflow","examples/universal","examples/workflow-mixed","examples/workflow-complex"}{t.Run(p,func(t *testing.T){if e:=runStudioConfig("check",[]string{"--root",filepath.Join(root,p)});e!=nil{t.Fatal(e)}})}
}

func TestIntegrationUnifiedMigration(t *testing.T){
 requireJust(t);dir:=t.TempDir();jf:=filepath.Join(dir,"justfile");old:=filepath.Join(dir,"studio.justfile.yaml");path:=filepath.Join(dir,"studio.yaml")
 for p,data:=range map[string]string{jf:"test:\n    @echo test\n",old:"version: 1\ngroups:\n  Development: {}\nrecipes:\n  test:\n    group: Development\n    label: Custom label\n",path:"version: 2\napplications:\n  cli:\n    executable: [echo]\ncommands:\n  hello:\n    application: cli\n    args: [hello]\n"}{if e:=os.WriteFile(p,[]byte(data),0600);e!=nil{t.Fatal(e)}}
 before,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
 if e=runStudioConfig("migrate",[]string{"-r",dir,"--no-ai","--dry-run"});e!=nil{t.Fatal(e)}
 after,e:=os.ReadFile(path);if e!=nil||string(before)!=string(after){t.Fatal("dry run modified catalog")}
 if e=runStudioConfig("migrate",[]string{"-r",dir,"--no-ai"});e!=nil{t.Fatal(e)}
 cfg,e:=config.Read(path);if e!=nil||cfg.Version!=3||cfg.Recipes["test"].Label==nil||*cfg.Recipes["test"].Label!="Custom label"{t.Fatal(cfg,e)}
 if _,ok:=cfg.Catalog["commands"];!ok{t.Fatal("commands lost")}
 if b,e:=os.ReadFile(path+".bak");e!=nil||string(b)!=string(before){t.Fatal("catalog backup missing",e)}
 if e=runStudioConfig("check",[]string{"-r",dir,"--no-ai"});e!=nil{t.Fatal(e)}
 if e=runStudioConfig("migrate",[]string{"-r",dir,"--no-ai"});e!=nil{t.Fatal(e)}
 if _,e=os.Stat(old);e!=nil{t.Fatal("legacy original removed",e)}
}
