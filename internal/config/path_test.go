package config
import("testing";"path/filepath";"os")
func TestSidecarPaths(t *testing.T){
 dir:=t.TempDir();jf:=filepath.Join(dir,"justfile");p:=filepath.Join(dir,"studio.justfile.yaml")
 if DefaultPath(jf)!=p||ExistingPath(jf)!=p{t.Fatal("canonical path")}
 if e:=os.WriteFile(jf+".studio",nil,0600);e!=nil{t.Fatal(e)}
 if ExistingPath(jf)!=jf+".studio"{t.Fatal("legacy fallback")}
 if e:=os.WriteFile(p,nil,0600);e!=nil{t.Fatal(e)}
 if ExistingPath(jf)!=p{t.Fatal("canonical precedence")}
}
