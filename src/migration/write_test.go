package migration
import("os";"path/filepath";"testing")
func TestSaveRejectsConcurrentEdit(t *testing.T){
 p:=filepath.Join(t.TempDir(),"justfile");if e:=os.WriteFile(p,[]byte("old"),0600);e!=nil{t.Fatal(e)}
 s,e:=Capture(p);if e!=nil{t.Fatal(e)}
 if e=os.WriteFile(p,[]byte("edited"),0600);e!=nil{t.Fatal(e)}
 if e=Save(p,s,[]byte("new"));e==nil{t.Fatal("overwrote concurrent change")}
 b,e:=os.ReadFile(p);if e!=nil||string(b)!="edited"{t.Fatal("lost edit")}
}
