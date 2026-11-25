package main
import("testing";"os";"path/filepath")
func TestWizardConfigRoundTrip(t *testing.T){
 path:=filepath.Join(t.TempDir(),"justfile.wizard")
 data:=[]byte("version: 1\nrecipes:\n  build:\n    label: Custom build\n    parameters:\n      target:\n        type: select\n        options: [linux, darwin]\n")
 if err:=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}
 c,err:=readWizardConfig(path);if err!=nil{t.Fatal(err)}
 rs:=[]recipe{{Name:"build",Group:"Build",Params:[]parameter{{Name:"target"},{Name:"arch"}}},{Name:"test",Group:"Development"}}
 changes,issues:=reconcileWizard(c,rs,false);if len(changes)==0||len(issues)!=0{t.Fatalf("changes=%v issues=%v",changes,issues)}
 got:=applyWizardConfig(rs,c);if got[0].Label!="Custom build"||len(got[0].Params[0].UI.Options)!=2{t.Fatalf("lost settings: %+v",got[0])}
 changes,issues=reconcileWizard(c,rs,false);if len(changes)+len(issues)!=0{t.Fatalf("sync not idempotent: %v %v",changes,issues)}
}
func TestWizardPrune(t *testing.T){
 c:=&wizardConfig{Version:1,Groups:map[string]wizardGroup{},Recipes:map[string]wizardRecipe{"old":{}}}
 _,issues:=reconcileWizard(c,nil,false);if len(issues)!=1{t.Fatal(issues)}
 _,issues=reconcileWizard(c,nil,true);if len(issues)!=0||len(c.Recipes)!=0{t.Fatal("prune failed")}
}
