package main

import (
 "bytes"
 "os"
 "path/filepath"
 "strings"
 "testing"
)
func TestShowAndInit(t *testing.T){
 for _,key:=range []string{"DIR_MODELS_ROOT","DIR_MODELS_STABLE_DIFFUSION","DIR_MODELS_HUGGINGFACE","DIR_MODELS_HF_HUB","DIR_MODELS_OLLAMA","DIR_MODELS_GGUF","DIR_MODELS_FLUX","DIR_MODELS_Z_IMAGE","DIR_MODELS_CACHE"}{t.Setenv(key,"")}
 root:=filepath.Join(t.TempDir(),"models");t.Setenv("DIR_MODELS_ROOT",root)
 custom:=filepath.Join(t.TempDir(),"custom-hf");t.Setenv("DIR_MODELS_HUGGINGFACE",custom)
 var out bytes.Buffer
 if e:=run([]string{"show"},&out);e!=nil{t.Fatal(e)}
 if !strings.Contains(out.String(),"[MISSING]"){t.Fatal(out.String())}
 if _,e:=os.Stat(root);!os.IsNotExist(e){t.Fatal("show created root",e)}
 out.Reset()
 if e:=run([]string{"init"},&out);e!=nil{t.Fatal(e)}
 for _,p:=range []string{root,filepath.Join(root,"stable-diffusion"),custom,filepath.Join(custom,"hub"),filepath.Join(root,"ollama"),filepath.Join(root,"gguf"),filepath.Join(root,"flux"),filepath.Join(root,"z-image"),filepath.Join(root,"cache")}{if info,e:=os.Stat(p);e!=nil||!info.IsDir(){t.Fatalf("%s: %v",p,e)}}
 if strings.Count(out.String(),"[OK]")!=9{t.Fatal(out.String())}
 file:=filepath.Join(root,"gguf","existing.gguf");if e:=os.WriteFile(file,[]byte("existing"),0600);e!=nil{t.Fatal(e)}
 if e:=run([]string{"init"},&out);e!=nil{t.Fatal(e)}
 if b,e:=os.ReadFile(file);e!=nil||string(b)!="existing"{t.Fatal("model modified",e)}
}
