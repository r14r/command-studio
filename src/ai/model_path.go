package ai

import (
 "fmt"
 "os"
 "path/filepath"
)

// ModelDirectories resolves the shared model directory contract without modifying
// the process environment or creating directories.
func ModelDirectories() (map[string]string,error) {
 dirs:=map[string]string{}
 resolve:=func(key, fallback string) error {
  value:=os.Getenv(key);if value==""{value=fallback}
  if !filepath.IsAbs(value){return fmt.Errorf("%s must be absolute",key)}
  dirs[key]=filepath.Clean(value);return nil
 }
 root:=os.Getenv("DIR_MODELS_ROOT")
 if root==""{home,e:=os.UserHomeDir();if e!=nil{return nil,e};root=filepath.Join(home,"shared","models")}
 if e:=resolve("DIR_MODELS_ROOT",root);e!=nil{return nil,e}
 for _,entry:=range []struct{key,folder string}{
  {"DIR_MODELS_STABLE_DIFFUSION","stable-diffusion"},
  {"DIR_MODELS_HUGGINGFACE","huggingface"},
  {"DIR_MODELS_OLLAMA","ollama"},
  {"DIR_MODELS_GGUF","gguf"},
  {"DIR_MODELS_FLUX","flux"},
  {"DIR_MODELS_Z_IMAGE","z-image"},
  {"DIR_MODELS_CACHE","cache"},
 }{if e:=resolve(entry.key,filepath.Join(dirs["DIR_MODELS_ROOT"],entry.folder));e!=nil{return nil,e}}
 if e:=resolve("DIR_MODELS_HF_HUB",filepath.Join(dirs["DIR_MODELS_HUGGINGFACE"],"hub"));e!=nil{return nil,e}
 return dirs,nil
}

// ModelDir returns the canonical shared directory for standalone GGUF files.
func ModelDir()(string,error){
 dirs,e:=ModelDirectories();if e!=nil{return "",e};return dirs["DIR_MODELS_GGUF"],nil
}

// ModelPath only resolves canonical shared weights. Old installations must
// explicitly copy their weights to the shared directory; no file is moved or deleted.
func ModelPath(_ string,name string)(string,error){
 if filepath.Base(name)!=name||name=="."||name==".."||name==""{return "",fmt.Errorf("invalid model filename")}
 dir,e:=ModelDir();if e!=nil{return "",e}
 path:=filepath.Join(dir,name)
 if info,e:=os.Stat(path);e==nil{if !info.Mode().IsRegular(){return "",fmt.Errorf("model is not a regular file: %s",path)}}else if !os.IsNotExist(e){return "",e}
 return path,nil
}
