package ai
import("os";"path/filepath";"testing")
func TestModelPathSharedAndLegacy(t *testing.T){
 home:=t.TempDir();t.Setenv("HOME",home);t.Setenv("USERPROFILE",home);t.Setenv("COMMAND_STUDIO_MODELS_DIR","")
 shared,e:=ModelDir();if e!=nil{t.Fatal(e)};want:=filepath.Join(home,"shared","models","huggingface","gguf");if shared!=want{t.Fatal(shared,want)}
 data:=t.TempDir();name:="test.gguf";old:=filepath.Join(data,"models",name)
 if e=os.MkdirAll(filepath.Dir(old),0700);e!=nil{t.Fatal(e)};if e=os.WriteFile(old,[]byte("GGUFfixture"),0600);e!=nil{t.Fatal(e)}
 if p,e:=ModelPath(data,name);e!=nil||p!=old{t.Fatal(p,e)}
 if e=os.MkdirAll(shared,0700);e!=nil{t.Fatal(e)};path:=filepath.Join(shared,name);if e=os.WriteFile(path,[]byte("GGUFshared"),0600);e!=nil{t.Fatal(e)}
 if p,e:=ModelPath(data,name);e!=nil||p!=path{t.Fatal(p,e)}
 if _,e:=ModelPath(data,"../outside.gguf");e==nil{t.Fatal("traversal accepted")}
 t.Setenv("COMMAND_STUDIO_MODELS_DIR","relative");if _,e:=ModelDir();e==nil{t.Fatal("relative override accepted")}
 t.Setenv("COMMAND_STUDIO_MODELS_DIR",data);if p,e:=ModelDir();e!=nil||p!=data{t.Fatal(p,e)}
}
