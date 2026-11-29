package ai

import (
 "fmt"
 "os"
 "path/filepath"
)

// ModelDir is the shared directory for standalone Hugging Face GGUF weights.
func ModelDir()(string,error){
 if value:=os.Getenv("COMMAND_STUDIO_MODELS_DIR");value!=""{
  if !filepath.IsAbs(value){return "",fmt.Errorf("COMMAND_STUDIO_MODELS_DIR must be absolute")}
  return filepath.Clean(value),nil
 }
 home,e:=os.UserHomeDir();if e!=nil{return "",e}
 return filepath.Join(home,"shared","models","huggingface","gguf"),nil
}

// ModelPath prefers shared weights, retaining read access to legacy downloads.
func ModelPath(dataDir,name string)(string,error){
 if filepath.Base(name)!=name||name=="."||name==".."||name==""{return "",fmt.Errorf("invalid model filename")}
 dir,e:=ModelDir();if e!=nil{return "",e}
 shared:=filepath.Join(dir,name)
 if info,e:=os.Stat(shared);e==nil{if !info.Mode().IsRegular(){return "",fmt.Errorf("model is not a regular file: %s",shared)};return shared,nil}else if !os.IsNotExist(e){return "",e}
 old:=filepath.Join(dataDir,"models",name)
 if info,e:=os.Stat(old);e==nil&&info.Mode().IsRegular(){return old,nil}
 return shared,nil
}
