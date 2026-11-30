package ai

import (
 "context"
 "os"
 "path/filepath"
 "testing"
)

func resetModelEnv(t *testing.T) string{
 t.Helper()
 home:=t.TempDir();t.Setenv("HOME",home);t.Setenv("USERPROFILE",home)
 for _,key:=range []string{"DIR_MODELS_ROOT","DIR_MODELS_STABLE_DIFFUSION","DIR_MODELS_HUGGINGFACE","DIR_MODELS_HF_HUB","DIR_MODELS_OLLAMA","DIR_MODELS_GGUF","DIR_MODELS_FLUX","DIR_MODELS_Z_IMAGE","DIR_MODELS_CACHE","COMMAND_STUDIO_MODELS_DIR"}{t.Setenv(key,"")}
 return home
}
func TestModelPathCanonicalOnly(t *testing.T){
 home:=resetModelEnv(t);data:=t.TempDir();name:="test.gguf"
 want:=filepath.Join(home,"shared","models","gguf",name)
 for _,old:=range []string{filepath.Join(data,"models",name),filepath.Join(home,"shared","models","huggingface","gguf",name)}{
  if e:=os.MkdirAll(filepath.Dir(old),0700);e!=nil{t.Fatal(e)}
  if e:=os.WriteFile(old,[]byte("GGUFfixture"),0600);e!=nil{t.Fatal(e)}
 }
 if p,e:=ModelPath(data,name);e!=nil||p!=want{t.Fatal(p,e)}
 if _,e:=os.Stat(want);!os.IsNotExist(e){t.Fatal("unexpected canonical file",e)}
 if _,e:=ModelPath(data,"../outside.gguf");e==nil{t.Fatal("traversal accepted")}
}
func TestModelDirectoryDefaults(t *testing.T){
 home:=resetModelEnv(t);root:=filepath.Join(home,"shared","models")
 dirs,e:=ModelDirectories();if e!=nil{t.Fatal(e)}
 for key,want:=range map[string]string{"DIR_MODELS_ROOT":root,"DIR_MODELS_STABLE_DIFFUSION":filepath.Join(root,"stable-diffusion"),"DIR_MODELS_HUGGINGFACE":filepath.Join(root,"huggingface"),"DIR_MODELS_HF_HUB":filepath.Join(root,"huggingface","hub"),"DIR_MODELS_OLLAMA":filepath.Join(root,"ollama"),"DIR_MODELS_GGUF":filepath.Join(root,"gguf"),"DIR_MODELS_FLUX":filepath.Join(root,"flux"),"DIR_MODELS_Z_IMAGE":filepath.Join(root,"z-image"),"DIR_MODELS_CACHE":filepath.Join(root,"cache")}{if dirs[key]!=want{t.Fatalf("%s: %q != %q",key,dirs[key],want)}}
}
func TestModelDirectoryPrecedence(t *testing.T){
 resetModelEnv(t);root:=t.TempDir();t.Setenv("DIR_MODELS_ROOT",root)
 t.Setenv("COMMAND_STUDIO_MODELS_DIR","/legacy/models")
 if p,e:=ModelDir();e!=nil||p!=filepath.Join(root,"gguf"){t.Fatal(p,e)}
 custom:=filepath.Join(root,"custom","gguf");t.Setenv("DIR_MODELS_GGUF",custom)
 if p,e:=ModelDir();e!=nil||p!=custom{t.Fatal(p,e)}
 hf:=filepath.Join(root,"custom","hf");t.Setenv("DIR_MODELS_HUGGINGFACE",hf)
 dirs,e:=ModelDirectories();if e!=nil||dirs["DIR_MODELS_HF_HUB"]!=filepath.Join(hf,"hub"){t.Fatal(dirs,e)}
 t.Setenv("DIR_MODELS_GGUF","relative");if _,e:=ModelDir();e==nil{t.Fatal("relative override accepted")}
}
func TestDownloadReusesCanonicalGGUF(t *testing.T){
 resetModelEnv(t);data:=t.TempDir();dir,e:=ModelDir();if e!=nil{t.Fatal(e)}
 if e=os.MkdirAll(dir,0700);e!=nil{t.Fatal(e)}
 if e=os.WriteFile(filepath.Join(dir,"qwen2.5-0.5b-instruct-q4_k_m.gguf"),[]byte("existing GGUF weights"),0600);e!=nil{t.Fatal(e)}
 if e=Download(context.Background(),data,"qwen2.5-0.5b",nil);e!=nil{t.Fatal(e)}
}
