package main

import (
 "bytes"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestAIModelDetails(t *testing.T){
 dir:=t.TempDir();shared:=t.TempDir();t.Setenv("DIR_MODELS_GGUF",shared)
 legacy:=filepath.Join(dir,"models");if e:=os.MkdirAll(legacy,0700);e!=nil{t.Fatal(e)}
 a:=filepath.Join(shared,"qwen2.5-1.5b-instruct-q4_k_m.gguf")
 b:=filepath.Join(legacy,"qwen2.5-0.5b-instruct-q4_k_m.gguf")
 for _,p:=range []string{a,b}{if e:=os.WriteFile(p,[]byte("GGUFfixture"),0600);e!=nil{t.Fatal(e)}}
 var out bytes.Buffer
 if e:=printAIModels(&out,dir,true);e!=nil{t.Fatal(e)}
 for _,want:=range []string{a,filepath.Join(shared,filepath.Base(b)),"Storage: shared","Storage: not installed","Size: 11 bytes"}{if !strings.Contains(out.String(),want){t.Fatalf("missing %q: %s",want,out.String())}}
 out.Reset();if e:=printAIModels(&out,dir,false);e!=nil{t.Fatal(e)};if strings.Contains(out.String(),"Path:"){t.Fatal(out.String())}
 if e:=os.Remove(a);e!=nil{t.Fatal(e)};out.Reset();if e:=printAIModels(&out,dir,true);e!=nil{t.Fatal(e)};if !strings.Contains(out.String(),"Storage: not installed"){t.Fatal(out.String())}
}
