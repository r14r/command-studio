package ai

import (
 "os"
 "path/filepath"
 "testing"
)

func TestModelPathSharedAndLegacy(t *testing.T){
 home:=t.TempDir()
 t.Setenv("HOME",home)
 t.Setenv("USERPROFILE",home)
 t.Setenv("DIR_MODELS_ROOT","")
 t.Setenv("DIR_MODELS_GGUF","")
 t.Setenv("COMMAND_STUDIO_MODELS_DIR","")
 shared,e:=ModelDir();if e!=nil{t.Fatal(e)}
 want:=filepath.Join(home,"shared","models","gguf")
 if shared!=want{t.Fatal(shared,want)}
 data:=t.TempDir()
 name:="test.gguf"
 old:=filepath.Join(data,"models",name)
 if e=os.MkdirAll(filepath.Dir(old),0700);e!=nil{t.Fatal(e)}
 if e=os.WriteFile(old,[]byte("GGUFfixture"),0600);e!=nil{t.Fatal(e)}
 if p,e:=ModelPath(data,name);e!=nil||p!=old{t.Fatal(p,e)}
 legacyShared:=filepath.Join(home,"shared","models","huggingface","gguf",name)
 if e=os.MkdirAll(filepath.Dir(legacyShared),0700);e!=nil{t.Fatal(e)}
 if e=os.WriteFile(legacyShared,[]byte("GGUFpreviousShared"),0600);e!=nil{t.Fatal(e)}
 if p,e:=ModelPath(data,name);e!=nil||p!=legacyShared{t.Fatal(p,e)}
 if e=os.MkdirAll(shared,0700);e!=nil{t.Fatal(e)}
 path:=filepath.Join(shared,name)
 if e=os.WriteFile(path,[]byte("GGUFcanonical"),0600);e!=nil{t.Fatal(e)}
 if p,e:=ModelPath(data,name);e!=nil||p!=path{t.Fatal(p,e)}
 if _,e:=ModelPath(data,"../outside.gguf");e==nil{t.Fatal("traversal accepted")}
}

func TestModelDirectoryPrecedence(t *testing.T){
 root:=t.TempDir()
 t.Setenv("DIR_MODELS_ROOT",root)
 t.Setenv("COMMAND_STUDIO_MODELS_DIR","/legacy/models")
 t.Setenv("DIR_MODELS_GGUF","")
 if p,e:=ModelDir();e!=nil||p!="/legacy/models"{t.Fatal(p,e)}
 custom:=filepath.Join(root,"custom","gguf")
 t.Setenv("DIR_MODELS_GGUF",custom)
 if p,e:=ModelDir();e!=nil||p!=custom{t.Fatal(p,e)}
 t.Setenv("DIR_MODELS_GGUF","relative")
 if _,e:=ModelDir();e==nil{t.Fatal("relative canonical override accepted")}
 t.Setenv("DIR_MODELS_GGUF","")
 t.Setenv("COMMAND_STUDIO_MODELS_DIR","")
 if p,e:=ModelDir();e!=nil||p!=filepath.Join(root,"gguf"){t.Fatal(p,e)}
 t.Setenv("DIR_MODELS_ROOT","relative")
 if _,e:=ModelDir();e==nil{t.Fatal("relative root accepted")}
}
